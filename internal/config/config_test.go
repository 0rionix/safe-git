package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	c := Defaults()
	if errs := c.Validate(); len(errs) != 0 {
		t.Fatalf("default config invalid: %v", errs)
	}
	if c.Mode != ModeBlock {
		t.Errorf("default mode = %q, want block", c.Mode)
	}
	if c.Commit.MaxSubjectLength != 72 {
		t.Errorf("default subject length = %d, want 72", c.Commit.MaxSubjectLength)
	}
	if c.AI.Enabled {
		t.Error("AI must be disabled by default")
	}
}

func TestLoadFile_ParsesExample(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".safe-git.yml")
	example := `version: 1
mode: strict

commit:
  convention: conventional
  max_subject_length: 60
  require_body_for_large_diff: true
  forbid_phrases:
    - "stuff"
    - "wip"

branch:
  allowed_patterns:
    - "feature/*"

push:
  max_commits_ahead: 5
  require_clean_worktree: true

pr:
  max_files_changed: 10
  max_lines_changed: 400
  require_sections:
    - Summary
    - Testing
  forbid_phrases:
    - "AI generated"

paths:
  high_risk:
    - "migrations/**"
  require_tests_when_changed:
    - changed: "src/**"
      tests:
        - "tests/**"
        - "**/*.test.*"

ai:
  enabled: true
  provider: ollama
  checks:
    - risk_summary
`
	if err := os.WriteFile(path, []byte(example), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if c.Mode != ModeStrict {
		t.Errorf("mode = %q", c.Mode)
	}
	if c.Commit.MaxSubjectLength != 60 {
		t.Errorf("subject length = %d", c.Commit.MaxSubjectLength)
	}
	if !c.Commit.RequireBodyForLargeDiff {
		t.Error("require_body_for_large_diff not parsed")
	}
	if len(c.Commit.ForbidPhrases) != 2 || c.Commit.ForbidPhrases[1] != "wip" {
		t.Errorf("forbid phrases = %v", c.Commit.ForbidPhrases)
	}
	if len(c.Branch.AllowedPatterns) != 1 {
		t.Errorf("branch patterns = %v", c.Branch.AllowedPatterns)
	}
	if c.Push.MaxCommitsAhead != 5 || !c.Push.RequireCleanWorktree {
		t.Errorf("push config = %+v", c.Push)
	}
	if c.PR.MaxFilesChanged != 10 || c.PR.MaxLinesChanged != 400 {
		t.Errorf("pr thresholds = %+v", c.PR)
	}
	if len(c.Paths.RequireTestsWhenChanged) != 1 {
		t.Fatalf("require_tests = %v", c.Paths.RequireTestsWhenChanged)
	}
	rt := c.Paths.RequireTestsWhenChanged[0]
	if rt.Changed != "src/**" || len(rt.Tests) != 2 {
		t.Errorf("require_tests entry = %+v", rt)
	}
	if !c.AI.Enabled || c.AI.Provider != "ollama" {
		t.Errorf("ai config = %+v", c.AI)
	}
}

func TestLoadFile_InvalidMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".safe-git.yml")
	if err := os.WriteFile(path, []byte("mode: bogus\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("expected validation error for bogus mode")
	}
}

func TestLoad_NoFileReturnsDefaults(t *testing.T) {
	c, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if c.Commit.MaxSubjectLength != 72 {
		t.Errorf("expected default 72, got %d", c.Commit.MaxSubjectLength)
	}
}

func TestLoad_FindsConfigInParent(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "sub", "deep")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".safe-git.yml"), []byte("mode: warn\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(child)
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != ModeWarn {
		t.Errorf("mode = %q, want warn", c.Mode)
	}
}
