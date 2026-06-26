package rules

import "testing"

func TestEvaluateCommit_Empty(t *testing.T) {
	f := EvaluateCommit(CommitInput{}, CommitRules{Convention: "conventional", MaxSubjectLength: 72})
	if len(f) != 1 || f[0].ID != "commit.empty_message" {
		t.Fatalf("expected empty_message, got %v", f)
	}
}

func TestEvaluateCommit_Valid(t *testing.T) {
	f := EvaluateCommit(
		CommitInput{Message: "fix: handle missing config file"},
		CommitRules{Convention: "conventional", MaxSubjectLength: 72},
	)
	if len(f) != 0 {
		t.Fatalf("expected no findings, got %v", f)
	}
}

func TestEvaluateCommit_BadFormat(t *testing.T) {
	f := EvaluateCommit(
		CommitInput{Message: "updated stuff"},
		CommitRules{Convention: "conventional", MaxSubjectLength: 72, ForbidPhrases: []string{"stuff"}},
	)
	ids := findingIDs(f)
	if !contains(ids, "commit.format") {
		t.Errorf("expected commit.format, got %v", ids)
	}
	if !contains(ids, "commit.forbidden_phrase") {
		t.Errorf("expected commit.forbidden_phrase, got %v", ids)
	}
}

func TestEvaluateCommit_ScopedAndBreaking(t *testing.T) {
	cases := []string{
		"feat(api)!: redesign endpoint",
		"fix(parser): handle quotes",
		"chore: bump deps",
	}
	cfg := CommitRules{Convention: "conventional", MaxSubjectLength: 72}
	for _, msg := range cases {
		if f := EvaluateCommit(CommitInput{Message: msg}, cfg); len(f) != 0 {
			t.Errorf("expected no findings for %q, got %v", msg, f)
		}
	}
}

func TestEvaluateCommit_TooLong(t *testing.T) {
	long := "fix: " + pad('a', 80)
	f := EvaluateCommit(CommitInput{Message: long}, CommitRules{Convention: "conventional", MaxSubjectLength: 72})
	ids := findingIDs(f)
	if !contains(ids, "commit.subject_length") {
		t.Errorf("expected subject_length, got %v", ids)
	}
}

func TestEvaluateCommit_NoConventionSkipsFormat(t *testing.T) {
	f := EvaluateCommit(CommitInput{Message: "anything goes"}, CommitRules{MaxSubjectLength: 72})
	if len(f) != 0 {
		t.Errorf("expected no findings when convention empty, got %v", f)
	}
}

func findingIDs(f []Finding) []string {
	out := make([]string, len(f))
	for i, x := range f {
		out[i] = x.ID
	}
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func pad(b byte, n int) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = b
	}
	return string(buf)
}
