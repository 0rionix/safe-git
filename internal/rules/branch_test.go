package rules

import "testing"

func TestEvaluateBranch_Allowed(t *testing.T) {
	f := EvaluateBranch("feature/login", []string{"feature/*", "fix/*"})
	if len(f) != 0 {
		t.Fatalf("expected no findings, got %v", f)
	}
}

func TestEvaluateBranch_Denied(t *testing.T) {
	f := EvaluateBranch("wip", []string{"feature/*", "fix/*"})
	if len(f) != 1 || f[0].ID != "branch.name_policy" {
		t.Fatalf("expected name_policy finding, got %v", f)
	}
	if !f[0].Severity.Blocks() {
		t.Error("expected blocking severity")
	}
}

func TestEvaluateBranch_NoPolicyAllowsAll(t *testing.T) {
	if f := EvaluateBranch("anything", nil); len(f) != 0 {
		t.Fatalf("expected no findings with empty policy, got %v", f)
	}
}

func TestEvaluateBranch_Empty(t *testing.T) {
	f := EvaluateBranch("", []string{"feature/*"})
	if len(f) != 1 || f[0].ID != "branch.empty" {
		t.Fatalf("expected branch.empty, got %v", f)
	}
}

func TestHasBlocking(t *testing.T) {
	mixed := []Finding{{Severity: SeverityWarn}, {Severity: SeverityError}}
	if !HasBlocking(mixed) {
		t.Error("expected blocking")
	}
	if HasBlocking([]Finding{{Severity: SeverityWarn}}) {
		t.Error("warn should not block")
	}
}
