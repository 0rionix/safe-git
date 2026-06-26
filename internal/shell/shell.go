package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrNotFound is returned when a real binary cannot be located.
var ErrNotFound = errors.New("binary not found")

// selfNames are the names of this project's own binaries. They are skipped
// during PATH lookup so the wrapper never accidentally resolves to itself.
var selfNames = map[string]bool{
	"safe-git": true,
	"safe-gh":  true,
	"sgit":     true,
	"sgh":      true,
}

// ResolveGit returns the path to the real git binary.
//
// Resolution order:
//  1. SAFE_GIT_REAL_GIT environment variable
//  2. "git" looked up in PATH (skipping this wrapper's own binaries)
func ResolveGit() (string, error) {
	if p := os.Getenv("SAFE_GIT_REAL_GIT"); p != "" {
		return resolveExplicit(p)
	}
	return resolvePath("git")
}

// ResolveGH returns the path to the real gh binary.
func ResolveGH() (string, error) {
	if p := os.Getenv("SAFE_GIT_REAL_GH"); p != "" {
		return resolveExplicit(p)
	}
	return resolvePath("gh")
}

func resolveExplicit(p string) (string, error) {
	if filepath.IsAbs(p) {
		if isExecutable(p) {
			return p, nil
		}
		return "", fmt.Errorf("%w: %s", ErrNotFound, p)
	}
	return resolvePath(p)
}

// resolvePath looks up name in PATH, skipping any entry that resolves to one
// of this project's own wrapper binaries to prevent recursive calls.
func resolvePath(name string) (string, error) {
	if selfNames[strings.ToLower(filepath.Base(name))] {
		// The wrapper must never resolve to itself by its own name.
		return "", fmt.Errorf("%w: refusing to resolve wrapper self %q", ErrNotFound, name)
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	if selfNames[strings.ToLower(filepath.Base(path))] {
		return "", fmt.Errorf("%w: resolved to wrapper binary %q", ErrNotFound, path)
	}
	return path, nil
}

// Run executes the resolved binary with args, streaming stdout/stderr to the
// caller's terminals and preserving the child exit code. The returned exit
// code is valid even when err is nil.
func Run(ctx context.Context, path string, args []string, dir string, env []string) (int, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

// Capture runs the binary and returns captured stdout/stderr and exit code.
// Used for read-only inspection commands where the wrapper needs to parse
// output rather than stream it.
func Capture(ctx context.Context, path string, args []string, dir string, env []string) (stdout, stderr string, code int, err error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = env
	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return outBuf.String(), errBuf.String(), ee.ExitCode(), nil
		}
		return outBuf.String(), errBuf.String(), 1, err
	}
	return outBuf.String(), errBuf.String(), 0, nil
}
