package git

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/0rionix/safe-git/internal/shell"
)

// Runner executes git commands. It is an interface so tests can inject fakes
// without touching the real git binary or the network.
type Runner interface {
	Capture(ctx context.Context, args []string, dir string) (stdout, stderr string, code int, err error)
}

// RealRunner runs git via the resolved real binary.
type RealRunner struct {
	gitPath string
}

// NewRealRunner resolves the real git binary up front.
func NewRealRunner() (*RealRunner, error) {
	p, err := shell.ResolveGit()
	if err != nil {
		return nil, err
	}
	return &RealRunner{gitPath: p}, nil
}

func (r *RealRunner) Capture(ctx context.Context, args []string, dir string) (string, string, int, error) {
	env := append([]string(nil), osEnviron()...)
	return shell.Capture(ctx, r.gitPath, args, dir, env)
}

// FileStat summarizes one file in a diff.
type FileStat struct {
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

// DiffSummary aggregates a diff across files.
type DiffSummary struct {
	Files        []FileStat
	FilesChanged int
	LinesChanged int
}

// CurrentBranch returns the checked-out branch name.
func CurrentBranch(ctx context.Context, r Runner, dir string) (string, error) {
	out, _, code, err := r.Capture(ctx, []string{"symbolic-ref", "--quiet", "--short", "HEAD"}, dir)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", errors.New("detached HEAD or no branch")
	}
	return strings.TrimSpace(out), nil
}

// StagedSummary returns a diff summary of staged changes.
func StagedSummary(ctx context.Context, r Runner, dir string) (*DiffSummary, error) {
	out, _, _, err := r.Capture(ctx, []string{"diff", "--cached", "--numstat"}, dir)
	if err != nil {
		return nil, err
	}
	return parseNumstat(out), nil
}

// RangeSummary returns a diff summary for a commit range (e.g. upstream..HEAD).
func RangeSummary(ctx context.Context, r Runner, dir, rangeSpec string) (*DiffSummary, error) {
	out, _, _, err := r.Capture(ctx, []string{"diff", "--numstat", rangeSpec}, dir)
	if err != nil {
		return nil, err
	}
	return parseNumstat(out), nil
}

// CommitsAhead returns the number of commits on HEAD not in upstream.
// Returns 0 with no error when there is no upstream configured.
func CommitsAhead(ctx context.Context, r Runner, dir string) (int, error) {
	out, _, code, err := r.Capture(ctx, []string{"rev-list", "--count", "@{upstream}..HEAD"}, dir)
	if err != nil {
		return 0, err
	}
	if code != 0 {
		return 0, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("parse commit count: %w", err)
	}
	if n < 0 {
		n = 0
	}
	return n, nil
}

// WorktreeDirty reports whether there are uncommitted or untracked changes.
func WorktreeDirty(ctx context.Context, r Runner, dir string) (bool, error) {
	out, _, _, err := r.Capture(ctx, []string{"status", "--porcelain"}, dir)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func parseNumstat(out string) *DiffSummary {
	s := &DiffSummary{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		fs := FileStat{Path: parts[2]}
		if parts[0] == "-" || parts[1] == "-" {
			fs.Binary = true
		} else {
			added, _ := strconv.Atoi(parts[0])
			deleted, _ := strconv.Atoi(parts[1])
			fs.Added = added
			fs.Deleted = deleted
		}
		s.Files = append(s.Files, fs)
		s.FilesChanged++
		s.LinesChanged += fs.Added + fs.Deleted
	}
	return s
}

// DiffForPR returns a best-effort diff summary for a pull request. It tries a
// base ref (provided or the common main/master), then the configured upstream,
// and finally staged changes, returning the first that yields usable output.
// This is a local approximation: it never requires network access.
func DiffForPR(ctx context.Context, r Runner, dir, baseFlag string) (*DiffSummary, error) {
	bases := []string{}
	if baseFlag != "" {
		bases = append(bases, baseFlag)
	}
	bases = append(bases, "main", "master")
	var lastErr error
	for _, base := range bases {
		spec := base + "..." + "HEAD"
		out, _, code, err := r.Capture(ctx, []string{"diff", "--numstat", spec}, dir)
		if err != nil {
			lastErr = err
			continue
		}
		if code == 0 {
			return parseNumstat(out), nil
		}
	}
	// Fall back to upstream..HEAD, then staged.
	if s, err := RangeSummary(ctx, r, dir, "@{upstream}..HEAD"); err == nil {
		return s, nil
	} else {
		lastErr = err
	}
	if s, err := StagedSummary(ctx, r, dir); err == nil {
		return s, nil
	}
	if lastErr == nil {
		lastErr = errors.New("could not compute a diff for the PR")
	}
	return &DiffSummary{}, lastErr
}

// ChangedPaths returns the file paths in a summary.
func ChangedPaths(s *DiffSummary) []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s.Files))
	for i, f := range s.Files {
		out[i] = f.Path
	}
	return out
}
