package rules

import (
	"regexp"
	"strings"
)

// CommitInput is the data needed to evaluate commit-message rules.
type CommitInput struct {
	// Message is the full proposed commit message.
	Message string
}

var conventionalRe = regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([^)]+\))?!?: .+`)

// EvaluateCommit returns findings for a proposed commit message.
//
// Checks: empty message, Conventional Commits format, subject length, and
// forbidden vague phrases.
func EvaluateCommit(in CommitInput, cfg CommitRules) []Finding {
	var findings []Finding
	msg := strings.TrimSpace(in.Message)
	subject := subjectLine(msg)

	if msg == "" {
		findings = append(findings, Finding{
			ID:         "commit.empty_message",
			Severity:   SeverityError,
			Message:    "commit message is empty",
			Suggestion: `provide a message, e.g. "fix: handle missing config"`,
		})
		return findings
	}

	if cfg.Convention == "conventional" && !conventionalRe.MatchString(subject) {
		findings = append(findings, Finding{
			ID:       "commit.format",
			Severity: SeverityError,
			Message:  "commit subject does not follow Conventional Commits",
			Line:     1,
			Suggestion: `use a form like "feat: ...", "fix: ...", "docs: ...", ` +
				`"refactor: ...", "test: ...", "chore: ..."`,
		})
	}

	if cfg.MaxSubjectLength > 0 && len(subject) > cfg.MaxSubjectLength {
		findings = append(findings, Finding{
			ID:       "commit.subject_length",
			Severity: SeverityError,
			Message:  "commit subject is too long",
			Line:     1,
			Suggestion: "keep the subject under " + itoa(cfg.MaxSubjectLength) +
				" characters (currently " + itoa(len(subject)) + ")",
		})
	}

	for _, phrase := range cfg.ForbidPhrases {
		phrase = strings.ToLower(strings.TrimSpace(phrase))
		if phrase == "" {
			continue
		}
		if strings.Contains(strings.ToLower(msg), phrase) {
			findings = append(findings, Finding{
				ID:         "commit.forbidden_phrase",
				Severity:   SeverityError,
				Message:    "commit message uses a forbidden vague phrase: " + quote(phrase),
				Line:       1,
				Suggestion: "rephrase the message to describe the change concretely",
			})
		}
	}

	return findings
}

// CommitRules is the subset of config relevant to commit checks.
type CommitRules struct {
	Convention       string
	MaxSubjectLength int
	ForbidPhrases    []string
}

func subjectLine(msg string) string {
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		return msg[:i]
	}
	return msg
}

func itoa(n int) string {
	// avoid importing strconv just for this
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func quote(s string) string {
	return "\"" + s + "\""
}
