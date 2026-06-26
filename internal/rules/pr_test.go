package rules

import "testing"

func TestEvaluatePR_HappyPath(t *testing.T) {
	cfg := PRRules{
		MaxFilesChanged: 25,
		MaxLinesChanged: 800,
		RequireSections: []string{"Summary", "Testing"},
	}
	in := PRInput{
		Title:        "fix: handle missing config",
		Body:         "## Summary\nFixes loading.\n\n## Testing\nAdded unit tests.",
		Files:        []string{"src/app.go", "tests/app_test.go"},
		FilesChanged: 2,
		LinesChanged: 40,
	}
	if f := EvaluatePR(in, cfg); len(f) != 0 {
		t.Fatalf("expected no findings, got %v", f)
	}
}

func TestEvaluatePR_MissingSectionAndVague(t *testing.T) {
	cfg := PRRules{
		RequireSections: []string{"Summary", "Testing"},
		ForbidPhrases:   []string{"AI generated"},
	}
	in := PRInput{
		Title: "minor changes",
		Body:  "AI generated code",
	}
	ids := findingIDs(EvaluatePR(in, cfg))
	if !contains(ids, "pr.title_low_information") {
		t.Errorf("want title_low_information, got %v", ids)
	}
	if !contains(ids, "pr.missing_section") {
		t.Errorf("want missing_section, got %v", ids)
	}
	if !contains(ids, "pr.forbidden_phrase") {
		t.Errorf("want forbidden_phrase, got %v", ids)
	}
}

func TestEvaluatePR_TooLarge(t *testing.T) {
	cfg := PRRules{MaxFilesChanged: 25, MaxLinesChanged: 800}
	in := PRInput{Title: "feat: big change", Body: "## Summary\nx\n", FilesChanged: 42, LinesChanged: 1000}
	ids := findingIDs(EvaluatePR(in, cfg))
	count := 0
	for _, id := range ids {
		if id == "pr.too_large" {
			count++
		}
	}
	if count != 2 {
		t.Errorf("expected two too_large findings (files+lines), got %d: %v", count, ids)
	}
}

func TestEvaluatePR_Empty(t *testing.T) {
	f := EvaluatePR(PRInput{}, PRRules{RequireSections: []string{"Summary"}})
	if len(f) == 0 {
		t.Fatal("expected findings for empty PR")
	}
}

func TestEvaluatePR_HighRiskAndMissingTests(t *testing.T) {
	cfg := PRRules{
		HighRisk:     []string{"migrations/**"},
		RequireTests: []RequireTestsRule{{Changed: "src/**", Tests: []string{"tests/**"}}},
	}
	in := PRInput{
		Title: "feat: add migration",
		Body:  "## Summary\nx\n## Testing\nmanual",
		Files: []string{"migrations/0001.sql", "src/app.go"},
	}
	ids := findingIDs(EvaluatePR(in, cfg))
	if !contains(ids, "pr.high_risk_path") {
		t.Errorf("want high_risk_path, got %v", ids)
	}
	if !contains(ids, "pr.missing_tests") {
		t.Errorf("want missing_tests, got %v", ids)
	}
}

func TestPresentSections(t *testing.T) {
	body := "## Summary\nfoo\n### Sub\n## Testing\n## Risk\n"
	got := presentSections(body)
	want := []string{"summary", "testing", "risk"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
