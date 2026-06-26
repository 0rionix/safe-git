package rules

import "testing"

func TestMatchGlob(t *testing.T) {
	patterns := []string{"migrations/**", "src/**", "**/*.test.*", ".github/workflows/**"}
	cases := []struct {
		path string
		want bool
	}{
		{"migrations/0001_init.sql", true},
		{"migrations/nested/0002.sql", true},
		{"src/app/main.go", true},
		{"src/a/b/c.go", true},
		{"pkg/app/foo.test.go", true},
		{".github/workflows/deploy.yml", true},
		{"README.md", false},
		{"docs/config.md", false},
	}
	for _, tc := range cases {
		if got := MatchGlob(patterns, tc.path); got != tc.want {
			t.Errorf("MatchGlob(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestGlob_StarDoesNotCrossSlash(t *testing.T) {
	if MatchGlob([]string{"src/*"}, "src/a/b.go") {
		t.Error("single star should not cross path separator")
	}
	if !MatchGlob([]string{"src/*"}, "src/a.go") {
		t.Error("single star should match within a segment")
	}
}
