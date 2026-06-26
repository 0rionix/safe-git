package git

import (
	"context"
	"testing"
)

type stubRunner struct {
	out  string
	code int
}

func (s stubRunner) Capture(_ context.Context, _ []string, _ string) (string, string, int, error) {
	return s.out, "", s.code, nil
}

func TestParseNumstat(t *testing.T) {
	out := "10\t2\tsrc/a.go\n5\t0\tsrc/b.go\n-\t-\tlogo.png\n"
	s := parseNumstat(out)
	if s.FilesChanged != 3 {
		t.Errorf("files = %d", s.FilesChanged)
	}
	if s.LinesChanged != 17 {
		t.Errorf("lines = %d", s.LinesChanged)
	}
	if !s.Files[2].Binary {
		t.Error("third file should be binary")
	}
}

func TestStagedSummary(t *testing.T) {
	r := stubRunner{out: "1\t1\tx.go\n"}
	s, err := StagedSummary(context.Background(), r, "")
	if err != nil {
		t.Fatal(err)
	}
	if s.FilesChanged != 1 || s.Files[0].Path != "x.go" {
		t.Errorf("summary = %+v", s)
	}
}

func TestCurrentBranch_NoBranch(t *testing.T) {
	r := stubRunner{code: 1}
	if _, err := CurrentBranch(context.Background(), r, ""); err == nil {
		t.Error("expected error on detached HEAD")
	}
}

func TestCurrentBranch_OK(t *testing.T) {
	r := stubRunner{out: "feature/x\n"}
	b, err := CurrentBranch(context.Background(), r, "")
	if err != nil {
		t.Fatal(err)
	}
	if b != "feature/x" {
		t.Errorf("branch = %q", b)
	}
}

func TestChangedPaths_NilSafe(t *testing.T) {
	if p := ChangedPaths(nil); p != nil {
		t.Errorf("expected nil, got %v", p)
	}
}
