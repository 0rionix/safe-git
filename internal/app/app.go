// Package app orchestrates the safe-git / safe-gh command flow: flag parsing,
// config loading, deterministic checks, reporting, and passthrough to the real
// underlying binary. Both the long and short entrypoints share this logic so
// alias behavior never diverges.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/0rionix/safe-git/internal/config"
	"github.com/0rionix/safe-git/internal/gh"
	"github.com/0rionix/safe-git/internal/git"
	"github.com/0rionix/safe-git/internal/report"
	"github.com/0rionix/safe-git/internal/rules"
	"github.com/0rionix/safe-git/internal/shell"
)

// ExitBlocked is returned to the OS when a guard rule blocks the command.
const ExitBlocked = 2

// Options holds shared execution dependencies so they can be injected in tests.
type Options struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Stdin   io.Reader
	Dir     string
	Env     []string
	Git     git.Runner // inspects git state; defaults to the real binary
	GitPath string     // explicit path to forward to (tests can stub)
	GHPath  string
	// ExecFn runs the underlying binary. When nil, shell.Run is used. Tests
	// inject a fake to assert argument passthrough and exit-code preservation
	// without spawning real processes.
	ExecFn func(path string, args []string) int
}

func (o *Options) stdout() io.Writer {
	if o.Stdout != nil {
		return o.Stdout
	}
	return os.Stdout
}

func (o *Options) stderr() io.Writer {
	if o.Stderr != nil {
		return o.Stderr
	}
	return os.Stderr
}

func (o *Options) dir() string {
	if o.Dir != "" {
		return o.Dir
	}
	d, _ := os.Getwd()
	return d
}

func (o *Options) env() []string {
	if o.Env != nil {
		return o.Env
	}
	return os.Environ()
}

type safeFlags struct {
	allowUnsafe bool
	reason      string
	reportFmt   report.Format
}

// extractSafeFlags scans args for safe-git/safe-gh's own flags and returns the
// remaining arguments to forward verbatim to the underlying command.
func extractSafeFlags(args []string) ([]string, safeFlags) {
	var remaining []string
	sf := safeFlags{reportFmt: report.FormatText}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--allow-unsafe":
			sf.allowUnsafe = true
		case a == "--reason" && i+1 < len(args):
			sf.reason = args[i+1]
			i++
		case strings.HasPrefix(a, "--reason="):
			sf.reason = strings.TrimPrefix(a, "--reason=")
		case a == "--report" && i+1 < len(args):
			sf.reportFmt = report.Format(args[i+1])
			i++
		case strings.HasPrefix(a, "--report="):
			sf.reportFmt = report.Format(strings.TrimPrefix(a, "--report="))
		default:
			remaining = append(remaining, a)
		}
	}
	return remaining, sf
}

// RunGit implements the safe-git flow. It returns the process exit code.
func RunGit(args []string, opts *Options) int {
	if opts == nil {
		opts = &Options{}
	}
	remaining, sf := extractSafeFlags(args)

	if len(remaining) == 0 || remaining[0] == "--help" || remaining[0] == "-h" {
		printGitHelp(opts.stderr())
		return 0
	}

	cmd := remaining[0]
	rest := remaining[1:]

	cfg, cfgErr := config.Load(opts.dir())
	if cfgErr != nil {
		fmt.Fprintf(opts.stderr(), "safe-git: config error: %v\n", cfgErr)
		return ExitBlocked
	}

	switch cmd {
	case "commit":
		return runGitCommit(opts, cfg, sf, rest)
	case "push":
		return runGitPush(opts, cfg, sf, rest)
	case "install-hooks":
		return runInstallHooks(opts, rest)
	case "commit-hook", "pre-commit":
		return runHookCommit(opts, cfg, sf, rest)
	case "commit-msg-hook":
		return runHookCommitMsg(opts, cfg, sf, rest)
	case "push-hook", "pre-push":
		return runGitPush(opts, cfg, sf, nil)
	default:
		// Passthrough for status, diff, log, and everything else.
		return passthrough(opts, opts.GitPath, shell.ResolveGit, remaining)
	}
}

// RunGh implements the safe-gh flow. It returns the process exit code.
func RunGh(args []string, opts *Options) int {
	if opts == nil {
		opts = &Options{}
	}
	remaining, sf := extractSafeFlags(args)

	if len(remaining) == 0 || remaining[0] == "--help" || remaining[0] == "-h" {
		printGhHelp(opts.stderr())
		return 0
	}

	if remaining[0] != "pr" {
		return passthrough(opts, opts.GHPath, shell.ResolveGH, remaining)
	}
	if len(remaining) < 2 {
		return passthrough(opts, opts.GHPath, shell.ResolveGH, remaining)
	}
	sub := remaining[1]
	prArgs := remaining[2:]

	cfg, cfgErr := config.Load(opts.dir())
	if cfgErr != nil {
		fmt.Fprintf(opts.stderr(), "safe-gh: config error: %v\n", cfgErr)
		return ExitBlocked
	}

	switch sub {
	case "create", "edit":
		return runGhPR(opts, cfg, sf, sub, prArgs, remaining)
	case "merge":
		return runGhPRMerge(opts, sf, remaining)
	case "view", "ready", "list", "diff", "checks", "status":
		return passthrough(opts, opts.GHPath, shell.ResolveGH, remaining)
	default:
		return passthrough(opts, opts.GHPath, shell.ResolveGH, remaining)
	}
}

func runGitCommit(opts *Options, cfg *config.Config, sf safeFlags, rest []string) int {
	runner := opts.gitRunner()
	ctx := context.Background()

	var findings []rules.Finding

	// Staged changes: warn if nothing is staged (git would fail anyway).
	staged, err := git.StagedSummary(ctx, runner, opts.dir())
	if err == nil && staged.FilesChanged == 0 {
		findings = append(findings, rules.Finding{
			ID:         "commit.nothing_staged",
			Severity:   rules.SeverityWarn,
			Message:    "nothing is staged for commit",
			Suggestion: "stage changes with `git add` before committing",
		})
	}

	if msg, ok := extractCommitMessage(rest); ok {
		findings = append(findings, rules.EvaluateCommit(
			rules.CommitInput{Message: msg},
			toCommitRules(cfg),
		)...)
	}

	if block := decide(cfg, sf, findings); block {
		report.Report(opts.stderr(), "commit", findings, sf.reportFmt)
		printBypassHint(opts.stderr(), "safe-git commit", sf)
		return ExitBlocked
	}
	if len(findings) > 0 {
		report.Report(opts.stderr(), "commit", findings, sf.reportFmt)
	}
	return passthroughArgs(opts, opts.GitPath, shell.ResolveGit, append([]string{"commit"}, rest...))
}

func runGitPush(opts *Options, cfg *config.Config, sf safeFlags, rest []string) int {
	runner := opts.gitRunner()
	ctx := context.Background()

	var findings []rules.Finding

	branch, err := git.CurrentBranch(ctx, runner, opts.dir())
	if err == nil {
		findings = append(findings, rules.EvaluateBranch(branch, cfg.Branch.AllowedPatterns)...)
	} else {
		findings = append(findings, rules.Finding{
			ID:         "branch.empty",
			Severity:   rules.SeverityWarn,
			Message:    "could not determine branch for push",
			Suggestion: "ensure HEAD is on a named branch",
		})
	}

	if ahead, err := git.CommitsAhead(ctx, runner, opts.dir()); err == nil {
		if cfg.Push.MaxCommitsAhead > 0 && ahead > cfg.Push.MaxCommitsAhead {
			findings = append(findings, rules.Finding{
				ID:       "push.too_many_commits",
				Severity: rules.SeverityError,
				Message:  fmt.Sprintf("%d commits ahead of upstream; limit is %d", ahead, cfg.Push.MaxCommitsAhead),
				Suggestion: "split into smaller pushes or override with --allow-unsafe",
			})
		}
	}

	if cfg.Push.RequireCleanWorktree {
		if dirty, err := git.WorktreeDirty(ctx, runner, opts.dir()); err == nil && dirty {
			findings = append(findings, rules.Finding{
				ID:         "push.dirty_worktree",
				Severity:   rules.SeverityError,
				Message:    "worktree is dirty and require_clean_worktree is enabled",
				Suggestion: "commit or stash changes before pushing",
			})
		}
	}

	if block := decide(cfg, sf, findings); block {
		report.Report(opts.stderr(), "push", findings, sf.reportFmt)
		printBypassHint(opts.stderr(), "safe-git push", sf)
		return ExitBlocked
	}
	if len(findings) > 0 {
		report.Report(opts.stderr(), "push", findings, sf.reportFmt)
	}
	return passthroughArgs(opts, opts.GitPath, shell.ResolveGit, append([]string{"push"}, rest...))
}

func runGhPR(opts *Options, cfg *config.Config, sf safeFlags, sub string, prArgs []string, full []string) int {
	runner := opts.gitRunner()
	ctx := context.Background()

	prc := gh.ParsePR(prArgs)
	body, bodyResolved := prc.ResolveBody()

	base := flagValue(prArgs, "--base")

	summary, _ := git.DiffForPR(ctx, runner, opts.dir(), base)
	files := git.ChangedPaths(summary)

	findings := rules.EvaluatePR(rules.PRInput{
		Title:        prc.Title,
		Body:         body,
		Files:        files,
		FilesChanged: summary.FilesChanged,
		LinesChanged: summary.LinesChanged,
	}, toPRRules(cfg))

	if prc.HasBody && !bodyResolved {
		findings = append(findings, rules.Finding{
			ID:         "pr.body_unresolved",
			Severity:   rules.SeverityWarn,
			Message:    "PR body could not be inspected before creation",
			Suggestion: "use --body or --body-file with a concrete path so it can be reviewed",
		})
	}
	if prc.Fill && !prc.HasBody {
		findings = append(findings, rules.Finding{
			ID:         "pr.body_unresolved",
			Severity:   rules.SeverityWarn,
			Message:    "--fill will generate the PR body at run time and could not be inspected",
			Suggestion: "provide an explicit --body or --body-file for reviewability",
		})
	}

	if block := decide(cfg, sf, findings); block {
		report.Report(opts.stderr(), "pr "+sub, findings, sf.reportFmt)
		printBypassHint(opts.stderr(), "safe-gh pr "+sub, sf)
		return ExitBlocked
	}
	if len(findings) > 0 {
		report.Report(opts.stderr(), "pr "+sub, findings, sf.reportFmt)
	}
	return passthroughArgs(opts, opts.GHPath, shell.ResolveGH, full)
}

func runGhPRMerge(opts *Options, sf safeFlags, full []string) int {
	fmt.Fprintln(opts.stderr(), "safe-gh: pr merge is warning-only by default; forwarding to gh")
	return passthroughArgs(opts, opts.GHPath, shell.ResolveGH, full)
}

// decide reports whether findings should block the command, given the mode and
// bypass flags.
func decide(cfg *config.Config, sf safeFlags, findings []rules.Finding) bool {
	if sf.allowUnsafe {
		return false
	}
	switch cfg.Mode {
	case config.ModeOff:
		return false
	case config.ModeWarn:
		return false
	case config.ModeBlock:
		return rules.HasBlocking(findings)
	case config.ModeStrict:
		return len(rules.Filter(findings, rules.SeverityWarn)) > 0 || rules.HasBlocking(findings)
	}
	return rules.HasBlocking(findings)
}

func printBypassHint(w io.Writer, cmd string, sf safeFlags) {
	if sf.allowUnsafe {
		return
	}
	fmt.Fprintf(w, "Bypass with: %s --allow-unsafe", cmd)
	if sf.reason == "" {
		fmt.Fprint(w, " --reason \"<why>\"")
	}
	fmt.Fprintln(w)
}

func (o *Options) gitRunner() git.Runner {
	if o.Git != nil {
		return o.Git
	}
	r, err := git.NewRealRunner()
	if err != nil {
		return errRunner{err}
	}
	return r
}

type errRunner struct{ err error }

func (e errRunner) Capture(context.Context, []string, string) (string, string, int, error) {
	return "", "", 1, e.err
}

// passthrough resolves the real binary via resolve and streams the command.
func passthrough(opts *Options, explicit string, resolve func() (string, error), args []string) int {
	return passthroughArgs(opts, explicit, resolve, args)
}

func passthroughArgs(opts *Options, explicit string, resolve func() (string, error), args []string) int {
	path := explicit
	if path == "" {
		p, err := resolve()
		if err != nil {
			fmt.Fprintf(opts.stderr(), "safe-git: %v\n", err)
			return ExitBlocked
		}
		path = p
	}
	if opts.ExecFn != nil {
		return opts.ExecFn(path, args)
	}
	ctx := context.Background()
	code, err := shell.Run(ctx, path, args, opts.dir(), opts.env())
	if err != nil {
		fmt.Fprintf(opts.stderr(), "safe-git: %v\n", err)
		return ExitBlocked
	}
	return code
}

func extractCommitMessage(args []string) (string, bool) {
	var parts []string
	found := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "-m" || a == "--message") && i+1 < len(args):
			parts = append(parts, args[i+1])
			found = true
			i++
		case strings.HasPrefix(a, "--message="):
			parts = append(parts, strings.TrimPrefix(a, "--message="))
			found = true
		case strings.HasPrefix(a, "-m") && len(a) > 2 && a[2] != '-':
			parts = append(parts, a[2:])
			found = true
		}
	}
	return strings.Join(parts, "\n\n"), found
}

func flagValue(args []string, name string) string {
	prefix := name + "="
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, prefix) {
			return strings.TrimPrefix(a, prefix)
		}
	}
	return ""
}

func toCommitRules(cfg *config.Config) rules.CommitRules {
	return rules.CommitRules{
		Convention:       cfg.Commit.Convention,
		MaxSubjectLength: cfg.Commit.MaxSubjectLength,
		ForbidPhrases:    cfg.Commit.ForbidPhrases,
	}
}

func toPRRules(cfg *config.Config) rules.PRRules {
	pr := rules.PRRules{
		MaxFilesChanged: cfg.PR.MaxFilesChanged,
		MaxLinesChanged: cfg.PR.MaxLinesChanged,
		RequireSections: cfg.PR.RequireSections,
		ForbidPhrases:   cfg.PR.ForbidPhrases,
		HighRisk:        cfg.Paths.HighRisk,
	}
	for _, rt := range cfg.Paths.RequireTestsWhenChanged {
		pr.RequireTests = append(pr.RequireTests, rules.RequireTestsRule{
			Changed: rt.Changed,
			Tests:   rt.Tests,
		})
	}
	return pr
}

func runInstallHooks(opts *Options, rest []string) int {
	target := flagValue(rest, "--dir")
	if target == "" {
		target = filepath.Join(opts.dir(), ".git", "hooks")
	}
	hooks := map[string]string{
		"pre-commit": "#!/bin/sh\nsafe-git commit-hook\n",
		"commit-msg": "#!/bin/sh\nsafe-git commit-msg-hook \"$1\"\n",
		"pre-push":   "#!/bin/sh\nsafe-git push-hook\n",
	}
	for name, content := range hooks {
		p := filepath.Join(target, name)
		if existing, err := readIfExists(p); err == nil && strings.Contains(existing, managedMark) {
			continue
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			fmt.Fprintf(opts.stderr(), "safe-git: %v\n", err)
			return ExitBlocked
		}
		managed := "# safe-git managed hook\n" + content
		if err := os.WriteFile(p, []byte(managed), 0o755); err != nil {
			fmt.Fprintf(opts.stderr(), "safe-git: %v\n", err)
			return ExitBlocked
		}
		fmt.Fprintf(opts.stdout(), "installed %s\n", p)
	}
	return 0
}

const managedMark = "# safe-git managed hook"

func readIfExists(p string) (string, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func runHookCommit(opts *Options, cfg *config.Config, sf safeFlags, rest []string) int {
	runner := opts.gitRunner()
	ctx := context.Background()
	staged, _ := git.StagedSummary(ctx, runner, opts.dir())
	var findings []rules.Finding
	if staged.FilesChanged == 0 {
		// Pre-commit with nothing staged is not an error; let git proceed.
		return 0
	}
	if block := decide(cfg, sf, findings); block {
		report.Report(opts.stderr(), "pre-commit", findings, sf.reportFmt)
		return ExitBlocked
	}
	return 0
}

func runHookCommitMsg(opts *Options, cfg *config.Config, sf safeFlags, rest []string) int {
	if len(rest) == 0 {
		return 0
	}
	data, err := os.ReadFile(rest[0])
	if err != nil {
		fmt.Fprintf(opts.stderr(), "safe-git: cannot read commit message: %v\n", err)
		return ExitBlocked
	}
	findings := rules.EvaluateCommit(
		rules.CommitInput{Message: string(data)},
		toCommitRules(cfg),
	)
	if block := decide(cfg, sf, findings); block {
		report.Report(opts.stderr(), "commit-msg", findings, sf.reportFmt)
		printBypassHint(opts.stderr(), "safe-git commit", sf)
		return ExitBlocked
	}
	return 0
}

func printGitHelp(w io.Writer) {
	fmt.Fprint(w, `safe-git: local-first guardrails for git workflows

Usage:
  safe-git <git-command> [git-args...] [safe-git flags]

Guarded commands:
  commit          check staged changes and commit message
  push            check branch, commit count, and worktree state

Safe-git flags (not forwarded to git):
  --allow-unsafe          bypass blocking checks (prints a warning)
  --reason <text>         record why --allow-unsafe was used
  --report <text|json>    output format for findings

Examples:
  safe-git commit -m "fix: handle missing config"
  safe-git push
`)
}

func printGhHelp(w io.Writer) {
	fmt.Fprint(w, `safe-gh: local-first guardrails for GitHub CLI workflows

Usage:
  safe-gh <gh-command> [gh-args...] [safe-gh flags]

Guarded commands:
  pr create        validate PR title, body, size, and risk
  pr edit          validate edited title/body
  pr merge         warn-only passthrough

Safe-gh flags (not forwarded to gh):
  --allow-unsafe          bypass blocking checks (prints a warning)
  --reason <text>         record why --allow-unsafe was used
  --report <text|json>    output format for findings

Examples:
  safe-gh pr create --title "fix: handle missing config" --body-file pr.md
`)
}

// ErrPassthrough is reserved for future callers that need to distinguish a
// passthrough failure from a guard block.
var ErrPassthrough = errors.New("passthrough failed")
