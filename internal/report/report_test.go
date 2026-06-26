package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/0rionix/safe-git/internal/rules"
)

func TestReport_JSONShape(t *testing.T) {
	findings := []rules.Finding{
		{ID: "pr.missing_section", Severity: rules.SeverityError, Message: "missing Testing"},
		{ID: "pr.high_risk_path", Severity: rules.SeverityWarn, Message: "migrations/**", Path: "migrations/0001.sql"},
	}
	var buf bytes.Buffer
	if err := Report(&buf, "pr create", findings, FormatJSON); err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Command  string            `json:"command"`
		Blocked  bool              `json:"blocked"`
		Count    int               `json:"count"`
		Findings []rules.Finding   `json:"findings"`
	}
	if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, buf.String())
	}
	if rep.Command != "pr create" || rep.Count != 2 || !rep.Blocked {
		t.Errorf("unexpected report: %+v", rep)
	}
}

func TestReport_TextContainsSeverityAndFix(t *testing.T) {
	findings := []rules.Finding{
		{ID: "commit.format", Severity: rules.SeverityError, Message: "bad format", Suggestion: "use conventional"},
	}
	var buf bytes.Buffer
	Report(&buf, "commit", findings, FormatText)
	out := buf.String()
	if !strings.Contains(out, "ERROR commit.format") {
		t.Errorf("missing ERROR header: %s", out)
	}
	if !strings.Contains(out, "Fix:") {
		t.Errorf("missing Fix hint: %s", out)
	}
	if !strings.Contains(out, "safe-git blocked commit") {
		t.Errorf("missing blocked header: %s", out)
	}
}

func TestReport_TextNoFindingsIsEmpty(t *testing.T) {
	var buf bytes.Buffer
	Report(&buf, "commit", nil, FormatText)
	if buf.Len() != 0 {
		t.Errorf("expected no output, got %q", buf.String())
	}
}
