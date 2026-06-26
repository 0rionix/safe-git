package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/0rionix/safe-git/internal/config"
	"github.com/0rionix/safe-git/internal/rules"
)

// fakeRunner stubs git so tests never touch the real binary or network.
type fakeRunner struct {
	branch      string
	branchCode  int
	numstat     string
	commitsAhead int
	dirty       bool
}

func (f fakeRunner) Capture(_ context.Context, args []string, _ string) (string, string, int, error) {
	switch args[0] {
	case "symbolic-ref":
		return f.branch + "\n", "", f.branchCode, nil
	case "diff":
		return f.numstat, "", 0, nil
	case "rev-list":
		return strconv.Itoa(f.commitsAhead) + "\n", "", 0, nil
	case "status":
		if f.dirty {
			return " M dirty.go\n", "", 0, nil
		}
		return "", "", 0, nil
	}
	return "", "", 0, nil
}

// optsWithExec returns Options whose ExecFn records the call and returns code.
func optsWithExec(t *testing.T, fr fakeRunner, code int) (*Options, *execRecord) {
	t.Helper()
	rec := &execRecord{code: code}
	return &Options{
		Dir:     t.TempDir(),
		Git:     fr,
		GitPath: "git-stub", // sentinel: skip real binary resolution so ExecFn is used
		GHPath:  "gh-stub",
		Stderr:  &bytes.Buffer{},
		Stdout:  &bytes.Buffer{},
		ExecFn: func(path string, args []string) int {
			rec.path = path
			rec.args = args
			rec.called = true
			return rec.code
		},
	}, rec
}

type execRecord struct {
	called bool
	path   string
	args   []string
	code   int
}

func TestCommit_BlocksBadMessage(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, _ := optsWithExec(t, fr, 0)
	code := RunGit([]string{"commit", "-m", "bad"}, opts)
	if code != ExitBlocked {
		t.Fatalf("code = %d, want %d", code, ExitBlocked)
	}
	out := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(out, "commit.format") {
		t.Errorf("expected commit.format in report:\n%s", out)
	}
}

func TestCommit_AllowUnsafePassesThrough(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, rec := optsWithExec(t, fr, 7)
	code := RunGit([]string{"commit", "-m", "bad", "--allow-unsafe"}, opts)
	if code != 7 {
		t.Fatalf("code = %d, want 7 (passthrough)", code)
	}
	if !rec.called {
		t.Fatal("expected passthrough exec")
	}
	if rec.args[0] != "commit" {
		t.Errorf("passthrough args = %v", rec.args)
	}
	if !containsStr(rec.args, "bad") {
		t.Errorf("message arg not forwarded: %v", rec.args)
	}
	if containsStr(rec.args, "--allow-unsafe") {
		t.Errorf("--allow-unsafe must not be forwarded: %v", rec.args)
	}
}

func TestCommit_GoodMessage_PreservesExitCode(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, rec := optsWithExec(t, fr, 3)
	code := RunGit([]string{"commit", "-m", "fix: handle missing config"}, opts)
	if code != 3 {
		t.Fatalf("code = %d, want 3 (git exit code preserved)", code)
	}
	if !rec.called {
		t.Fatal("expected passthrough exec")
	}
}

func TestPush_BlocksBadBranch(t *testing.T) {
	fr := fakeRunner{branch: "wip", numstat: "1\t1\tsrc/a.go\n"}
	opts, _ := optsWithExec(t, fr, 0)
	code := RunGit([]string{"push"}, opts)
	if code != ExitBlocked {
		t.Fatalf("code = %d, want blocked", code)
	}
}

func TestPush_BlocksTooManyCommits(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "mode: block\npush:\n  max_commits_ahead: 3\nbranch:\n  allowed_patterns:\n    - \"feature/*\"\n")
	fr := fakeRunner{branch: "feature/x", commitsAhead: 10}
	opts := &Options{Dir: dir, Git: fr, Stderr: &bytes.Buffer{}, ExecFn: func(string, []string) int { return 0 }}
	if code := RunGit([]string{"push"}, opts); code != ExitBlocked {
		t.Fatalf("code = %d, want blocked", code)
	}
}

func TestStatus_PassthroughPreservesCode(t *testing.T) {
	fr := fakeRunner{}
	opts, rec := optsWithExec(t, fr, 11)
	code := RunGit([]string{"status", "--short"}, opts)
	if code != 11 {
		t.Fatalf("code = %d, want 11", code)
	}
	if rec.args[0] != "status" {
		t.Errorf("passthrough args = %v", rec.args)
	}
}

func TestModeWarn_DoesNotBlock(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, rec := optsWithExec(t, fr, 0)
	writeConfig(t, opts.Dir, "mode: warn\n")
	code := RunGit([]string{"commit", "-m", "bad"}, opts)
	if code != 0 {
		t.Fatalf("code = %d, want 0 in warn mode", code)
	}
	if !rec.called {
		t.Fatal("expected passthrough in warn mode")
	}
}

func TestPRCreate_BlocksMissingBody(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, rec := optsWithExec(t, fr, 0)
	code := RunGh([]string{"pr", "create", "--title", "fix: thing"}, opts)
	if code != ExitBlocked {
		t.Fatalf("code = %d, want blocked", code)
	}
	if rec.called {
		t.Error("should not passthrough when blocked")
	}
}

func TestPRCreate_GoodForwards(t *testing.T) {
	fr := fakeRunner{numstat: "1\t1\tsrc/a.go\n"}
	opts, rec := optsWithExec(t, fr, 0)
	body := "## Summary\ns\n## Changes\nc\n## Testing\nt\n## Risk\nr\n"
	code := RunGh([]string{"pr", "create", "--title", "fix: handle missing config loading", "--body", body}, opts)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !rec.called {
		t.Fatal("expected passthrough")
	}
	if rec.args[0] != "pr" || rec.args[1] != "create" {
		t.Errorf("passthrough args = %v", rec.args)
	}
}

func TestPRMerge_WarnsAndPassesThrough(t *testing.T) {
	fr := fakeRunner{}
	opts, _ := optsWithExec(t, fr, 0)
	code := RunGh([]string{"pr", "merge", "123"}, opts)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	out := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(out, "warning-only") {
		t.Errorf("expected merge warning, got: %s", out)
	}
}

func TestExtractSafeFlags(t *testing.T) {
	rem, sf := extractSafeFlags([]string{"commit", "-m", "x", "--report", "json", "--allow-unsafe"})
	if sf.allowUnsafe != true || sf.reportFmt != "json" {
		t.Errorf("flags = %+v", sf)
	}
	if containsStr(rem, "--report") || containsStr(rem, "json") {
		t.Errorf("safe flags leaked into passthrough: %v", rem)
	}
	if !containsStr(rem, "commit") {
		t.Errorf("git args lost: %v", rem)
	}
}

func TestExtractCommitMessage_Multiple(t *testing.T) {
	msg, ok := extractCommitMessage([]string{"-m", "subject", "-m", "body"})
	if !ok {
		t.Fatal("expected message found")
	}
	if msg != "subject\n\nbody" {
		t.Errorf("message = %q", msg)
	}
}

func TestDecide_Behavior(t *testing.T) {
	errFindings := []rules.Finding{{Severity: rules.SeverityError}}
	warnFindings := []rules.Finding{{Severity: rules.SeverityWarn}}
	if !decide(&config.Config{Mode: config.ModeBlock}, safeFlags{}, errFindings) {
		t.Error("block mode should block on errors")
	}
	if decide(&config.Config{Mode: config.ModeWarn}, safeFlags{}, errFindings) {
		t.Error("warn mode should not block")
	}
	if decide(&config.Config{Mode: config.ModeBlock}, safeFlags{allowUnsafe: true}, errFindings) {
		t.Error("allow-unsafe should bypass")
	}
	if !decide(&config.Config{Mode: config.ModeStrict}, safeFlags{}, warnFindings) {
		t.Error("strict mode should block on warnings")
	}
	if decide(&config.Config{Mode: config.ModeOff}, safeFlags{}, errFindings) {
		t.Error("off mode should never block")
	}
}

func writeConfig(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".safe-git.yml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func containsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
