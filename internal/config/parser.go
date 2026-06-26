package config

import (
	"fmt"
	"strconv"
	"strings"
)

// minimal YAML parser supporting the subset used by .safe-git.yml:
// nested mappings, sequences of scalars, and sequences of mappings.
// It intentionally avoids third-party dependencies.

type rawLine struct {
	indent int
	text   string
	lineNo int
}

type parseError struct {
	Line    int
	Message string
}

func (e *parseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

func tokenize(src string) []rawLine {
	var out []rawLine
	for i, raw := range strings.Split(src, "\n") {
		lineNo := i + 1
		trimmed := stripComment(raw)
		if strings.TrimSpace(trimmed) == "" {
			continue
		}
		indent := countIndent(trimmed)
		text := strings.TrimLeft(trimmed, " \t")
		out = append(out, rawLine{indent: indent, text: text, lineNo: lineNo})
	}
	return out
}

func stripComment(line string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || isSpace(line[i-1])) {
				return line[:i]
			}
		}
	}
	return line
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t'
}

func countIndent(s string) int {
	n := 0
	for n < len(s) && (s[n] == ' ') {
		n++
	}
	return n
}

func isItem(text string) bool {
	return text == "-" || strings.HasPrefix(text, "- ")
}

// parseDocument turns YAML source into nested map[string]any / []any / string.
func parseDocument(src string) (any, error) {
	lines := tokenize(src)
	pos := 0
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	val := parseBlock(lines, &pos, lines[0].indent)
	if pos != len(lines) {
		return nil, &parseError{Line: lines[pos].lineNo, Message: "unexpected indentation"}
	}
	return val, nil
}

func parseBlock(lines []rawLine, pos *int, indent int) any {
	if *pos >= len(lines) || lines[*pos].indent < indent {
		return nil
	}
	if isItem(lines[*pos].text) {
		return parseSeq(lines, pos, lines[*pos].indent)
	}
	return parseMap(lines, pos, lines[*pos].indent)
}

func parseMap(lines []rawLine, pos *int, indent int) map[string]any {
	m := map[string]any{}
	for *pos < len(lines) && lines[*pos].indent == indent && !isItem(lines[*pos].text) {
		ln := lines[*pos]
		key, val, hasVal := splitKeyVal(ln.text)
		*pos++
		if key == "" {
			// Not a mapping line at this level; stop to avoid infinite loop.
			break
		}
		if !hasVal {
			if *pos < len(lines) && lines[*pos].indent > indent {
				m[key] = parseBlock(lines, pos, lines[*pos].indent)
			} else {
				m[key] = nil
			}
		} else {
			m[key] = unquote(val)
		}
	}
	return m
}

func parseSeq(lines []rawLine, pos *int, indent int) []any {
	seq := []any{}
	for *pos < len(lines) && lines[*pos].indent == indent && isItem(lines[*pos].text) {
		ln := lines[*pos]
		content := strings.TrimSpace(strings.TrimPrefix(ln.text, "-"))
		if content == "" {
			*pos++
			if *pos < len(lines) && lines[*pos].indent > indent {
				seq = append(seq, parseBlock(lines, pos, lines[*pos].indent))
			} else {
				seq = append(seq, "")
			}
			continue
		}
		key, val, hasVal := splitKeyVal(content)
		if key != "" {
			// Inline mapping item: "- key: value" with optional deeper keys.
			m := map[string]any{}
			inlineIndent := indent + 2
			if hasVal {
				m[key] = unquote(val)
				*pos++
			} else {
				*pos++
				if *pos < len(lines) && lines[*pos].indent > inlineIndent {
					m[key] = parseBlock(lines, pos, lines[*pos].indent)
				} else {
					m[key] = nil
				}
			}
			for *pos < len(lines) && lines[*pos].indent == inlineIndent && !isItem(lines[*pos].text) {
				ln2 := lines[*pos]
				k2, v2, hv2 := splitKeyVal(ln2.text)
				*pos++
				if !hv2 {
					if *pos < len(lines) && lines[*pos].indent > inlineIndent {
						m[k2] = parseBlock(lines, pos, lines[*pos].indent)
					} else {
						m[k2] = nil
					}
				} else {
					m[k2] = unquote(v2)
				}
			}
			seq = append(seq, m)
		} else {
			seq = append(seq, unquote(content))
			*pos++
		}
	}
	return seq
}

func splitKeyVal(s string) (key, val string, hasVal bool) {
	s = strings.TrimSpace(s)
	idx := strings.Index(s, ":")
	if idx == -1 {
		return "", "", false
	}
	key = strings.TrimSpace(s[:idx])
	rest := strings.TrimSpace(s[idx+1:])
	if rest == "" {
		return key, "", false
	}
	return key, rest, true
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// asMap safely converts an any to map[string]any.
func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func getString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				return n
			}
		}
	}
	return 0
}

func getBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "true", "yes", "on", "1":
				return true
			}
		}
	}
	return false
}

func getStringSlice(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok {
		return nil
	}
	seq, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(seq))
	for _, item := range seq {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func getMapSlice(m map[string]any, key string) []map[string]any {
	v, ok := m[key]
	if !ok {
		return nil
	}
	seq, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(seq))
	for _, item := range seq {
		if mm, ok := item.(map[string]any); ok {
			out = append(out, mm)
		}
	}
	return out
}
