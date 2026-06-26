package rules

import (
	"strings"
)

// PRInput is the data needed to evaluate pull-request rules.
type PRInput struct {
	Title        string
	Body         string
	Files        []string
	FilesChanged int
	LinesChanged int
}

// PRRules is the subset of config relevant to PR checks.
type PRRules struct {
	MaxFilesChanged int
	MaxLinesChanged int
	RequireSections []string
	ForbidPhrases   []string
	HighRisk        []string
	RequireTests    []RequireTestsRule
}

// RequireTestsRule declares that a test path must change when Changed matches.
type RequireTestsRule struct {
	Changed string
	Tests   []string
}

// EvaluatePR returns findings for a proposed pull request.
func EvaluatePR(in PRInput, cfg PRRules) []Finding {
	var findings []Finding
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)

	if title == "" {
		findings = append(findings, Finding{
			ID:         "pr.title_empty",
			Severity:   SeverityError,
			Message:    "PR title is empty",
			Suggestion: "provide a concise, descriptive title",
		})
	} else if isLowInfo(title) {
		findings = append(findings, Finding{
			ID:         "pr.title_low_information",
			Severity:   SeverityError,
			Message:    "PR title is too vague: " + quote(title),
			Suggestion: "describe what the PR changes and why",
		})
	}

	if body == "" {
		findings = append(findings, Finding{
			ID:         "pr.empty_body",
			Severity:   SeverityError,
			Message:    "PR body is empty",
			Suggestion: "describe the change using the required sections",
		})
	} else {
		sections := presentSections(body)
		for _, want := range cfg.RequireSections {
			if !containsFold(sections, want) {
				findings = append(findings, Finding{
					ID:         "pr.missing_section",
					Severity:   SeverityError,
					Message:    "PR body is missing required section: " + want,
					Suggestion: "add a \"## " + want + "\" section to the PR body",
				})
			}
		}
		if isLowInfo(body) {
			findings = append(findings, Finding{
				ID:         "pr.low_information",
				Severity:   SeverityError,
				Message:    "PR body is too short to be useful",
				Suggestion: "explain the change, motivation, and testing approach",
			})
		}
	}

	for _, phrase := range cfg.ForbidPhrases {
		phrase = strings.ToLower(strings.TrimSpace(phrase))
		if phrase == "" {
			continue
		}
		hay := strings.ToLower(title + "\n" + body)
		if strings.Contains(hay, phrase) {
			findings = append(findings, Finding{
				ID:         "pr.forbidden_phrase",
				Severity:   SeverityError,
				Message:    "PR text uses a forbidden vague phrase: " + quote(phrase),
				Suggestion: "rephrase with concrete, descriptive wording",
			})
		}
	}

	if cfg.MaxFilesChanged > 0 && in.FilesChanged > cfg.MaxFilesChanged {
		findings = append(findings, Finding{
			ID:         "pr.too_large",
			Severity:   SeverityError,
			Message:    "PR changes " + itoa(in.FilesChanged) + " files; limit is " + itoa(cfg.MaxFilesChanged),
			Suggestion: "split the PR or override with --allow-unsafe",
		})
	}
	if cfg.MaxLinesChanged > 0 && in.LinesChanged > cfg.MaxLinesChanged {
		findings = append(findings, Finding{
			ID:         "pr.too_large",
			Severity:   SeverityError,
			Message:    "PR changes " + itoa(in.LinesChanged) + " lines; limit is " + itoa(cfg.MaxLinesChanged),
			Suggestion: "split the PR or override with --allow-unsafe",
		})
	}

	for _, path := range in.Files {
		if MatchGlob(cfg.HighRisk, path) {
			findings = append(findings, Finding{
				ID:         "pr.high_risk_path",
				Severity:   SeverityWarn,
				Message:    "changed high-risk path: " + path,
				Path:       path,
				Suggestion: "include a risk note in the PR body",
			})
		}
	}

	if missing := missingTests(in.Files, cfg.RequireTests); len(missing) > 0 {
		findings = append(findings, missing...)
	}

	return findings
}

// presentSections returns the lowercased level-2 section headers found in the
// body. Deeper headers (### and beyond) are intentionally ignored.
func presentSections(body string) []string {
	var sections []string
	for _, line := range strings.Split(body, "\n") {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "## ") && trim != "##" {
			continue
		}
		if strings.HasPrefix(trim, "###") {
			continue
		}
		name := strings.TrimSpace(strings.TrimPrefix(trim, "##"))
		sections = append(sections, strings.ToLower(name))
	}
	return sections
}

func missingTests(files []string, require []RequireTestsRule) []Finding {
	var findings []Finding
	changedSet := make(map[string]bool, len(files))
	for _, f := range files {
		changedSet[f] = true
	}
	for _, rule := range require {
		if rule.Changed == "" {
			continue
		}
		sourceChanged := false
		for _, f := range files {
			if matchSingle(rule.Changed, f) {
				sourceChanged = true
				break
			}
		}
		if !sourceChanged {
			continue
		}
		anyTest := false
		for _, t := range rule.Tests {
			for _, f := range files {
				if matchSingle(t, f) {
					anyTest = true
					break
				}
			}
			if anyTest {
				break
			}
		}
		if !anyTest {
			findings = append(findings, Finding{
				ID:         "pr.missing_tests",
				Severity:   SeverityWarn,
				Message:    "source changed under " + rule.Changed + " without matching tests",
				Suggestion: "add or update tests matching: " + strings.Join(rule.Tests, ", "),
			})
		}
	}
	return findings
}

// matchSingle wraps a single-pattern glob check for clarity in test rules.
func matchSingle(pattern, path string) bool {
	return MatchGlob([]string{pattern}, path)
}

func isLowInfo(s string) bool {
	words := len(strings.Fields(s))
	return words < 3
}

func containsFold(haystack []string, needle string) bool {
	needle = strings.ToLower(needle)
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}
