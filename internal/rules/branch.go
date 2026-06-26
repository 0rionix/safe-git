package rules

import "strings"

// EvaluateBranch returns findings for the current branch name.
//
// Checks that the branch matches one of the allowed glob patterns when any are
// configured.
func EvaluateBranch(branch string, allowed []string) []Finding {
	if len(allowed) == 0 {
		return nil
	}
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return []Finding{{
			ID:         "branch.empty",
			Severity:   SeverityError,
			Message:    "could not determine current branch (detached HEAD)",
			Suggestion: "checkout a named branch that matches the branch policy",
		}}
	}
	if MatchGlob(allowed, branch) {
		return nil
	}
	return []Finding{{
		ID:       "branch.name_policy",
		Severity: SeverityError,
		Message:  "branch \"" + branch + "\" does not match any allowed pattern",
		Suggestion: "rename the branch to match one of: " +
			strings.Join(allowed, ", "),
	}}
}
