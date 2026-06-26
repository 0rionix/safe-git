package rules

import "regexp"

// globToRegex compiles a path glob into a regexp.
//
// Supported syntax:
//   - ** matches any number of characters, including path separators
//   - *  matches any number of characters except the path separator
//   - ?  matches a single character except the path separator
//   - all other characters are matched literally
func globToRegex(pattern string) *regexp.Regexp {
	var b []byte
	b = append(b, '^')
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				b = append(b, []byte(".*")...)
				i++
			} else {
				b = append(b, []byte("[^/]*")...)
			}
		case '?':
			b = append(b, []byte("[^/]")...)
		case '.', '+', '(', ')', '|', '{', '}', '^', '$', '\\', '[', ']':
			b = append(b, '\\', c)
		default:
			b = append(b, c)
		}
	}
	b = append(b, '$')
	return regexp.MustCompile(string(b))
}

// MatchGlob reports whether path matches any of the glob patterns.
func MatchGlob(patterns []string, path string) bool {
	for _, p := range patterns {
		if p == "" {
			continue
		}
		if globToRegex(p).MatchString(path) {
			return true
		}
	}
	return false
}
