package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/0rionix/safe-git/internal/rules"
)

// Format selects how findings are rendered.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// Report writes findings for a blocked command to w. command is the user-facing
// command name (e.g. "pr create"). When format is json, the full structured
// report is written regardless of severity.
func Report(w io.Writer, command string, findings []rules.Finding, format Format) error {
	if format == FormatJSON {
		return writeJSON(w, command, findings)
	}
	return writeText(w, command, findings)
}

type jsonReport struct {
	Command  string          `json:"command"`
	Blocked  bool            `json:"blocked"`
	Count    int             `json:"count"`
	Findings []rules.Finding `json:"findings"`
}

func writeJSON(w io.Writer, command string, findings []rules.Finding) error {
	rep := jsonReport{
		Command:  command,
		Findings: findings,
		Count:    len(findings),
		Blocked:  rules.HasBlocking(findings),
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

func writeText(w io.Writer, command string, findings []rules.Finding) error {
	if len(findings) == 0 {
		return nil
	}
	blocking := rules.HasBlocking(findings)
	if blocking {
		fmt.Fprintf(w, "safe-git blocked %s: %d issue(s) found\n\n", command, len(findings))
	} else {
		fmt.Fprintf(w, "safe-git report for %s: %d finding(s)\n\n", command, len(findings))
	}
	for _, f := range findings {
		fmt.Fprintf(w, "%s %s\n", strings.ToUpper(string(f.Severity)), f.ID)
		if f.Path != "" {
			fmt.Fprintf(w, "  %s", f.Path)
			if f.Line > 0 {
				fmt.Fprintf(w, ":%d", f.Line)
			}
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "  %s\n", f.Message)
		if f.Suggestion != "" {
			fmt.Fprintf(w, "  Fix: %s\n", f.Suggestion)
		}
		fmt.Fprintln(w)
	}
	return nil
}
