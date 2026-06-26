package rules

// Severity ranks how strongly a finding affects command execution.
type Severity string

const (
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityError Severity = "error"
)

// Blocks reports whether this severity blocks guarded commands in block mode.
func (s Severity) Blocks() bool {
	return s == SeverityError
}

// Finding is the structured result of a single rule evaluation.
type Finding struct {
	ID         string   `json:"id"`
	Severity   Severity `json:"severity"`
	Message    string   `json:"message"`
	Path       string   `json:"path,omitempty"`
	Line       int      `json:"line,omitempty"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// HasBlocking reports whether any finding is an error.
func HasBlocking(findings []Finding) bool {
	for _, f := range findings {
		if f.Severity.Blocks() {
			return true
		}
	}
	return false
}

// Filter returns findings with the given severity.
func Filter(findings []Finding, sev Severity) []Finding {
	var out []Finding
	for _, f := range findings {
		if f.Severity == sev {
			out = append(out, f)
		}
	}
	return out
}
