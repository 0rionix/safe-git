package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveGit_EnvOverride(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "mygit")
	if runtime.GOOS == "windows" {
		fake += ".bat"
	}
	if err := os.WriteFile(fake, []byte("@echo off\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SAFE_GIT_REAL_GIT", fake)
	got, err := ResolveGit()
	if err != nil {
		t.Fatalf("ResolveGit: %v", err)
	}
	if got != fake {
		t.Errorf("ResolveGit = %q, want %q", got, fake)
	}
}

func TestResolveGit_RefusesSelfName(t *testing.T) {
	t.Setenv("SAFE_GIT_REAL_GIT", "")
	if _, err := resolvePath("safe-git"); err == nil {
		t.Error("expected error resolving wrapper self name")
	}
}

func TestResolveGH_RefusesSelfName(t *testing.T) {
	t.Setenv("SAFE_GIT_REAL_GH", "")
	if _, err := resolvePath("sgh"); err == nil {
		t.Error("expected error resolving wrapper self name")
	}
}
