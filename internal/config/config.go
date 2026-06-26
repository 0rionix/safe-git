package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Mode controls how findings affect command execution.
type Mode string

const (
	ModeOff    Mode = "off"
	ModeWarn   Mode = "warn"
	ModeBlock  Mode = "block"
	ModeStrict Mode = "strict"
)

type Config struct {
	Version int          `json:"version"`
	Mode    Mode         `json:"mode"`
	Commit  CommitConfig `json:"commit"`
	Branch  BranchConfig `json:"branch"`
	Push    PushConfig   `json:"push"`
	PR      PRConfig     `json:"pr"`
	Paths   PathsConfig  `json:"paths"`
	AI      AIConfig     `json:"ai"`
}

type CommitConfig struct {
	Convention             string   `json:"convention"`
	MaxSubjectLength       int      `json:"max_subject_length"`
	RequireBodyForLargeDiff bool    `json:"require_body_for_large_diff"`
	ForbidPhrases          []string `json:"forbid_phrases"`
}

type BranchConfig struct {
	AllowedPatterns []string `json:"allowed_patterns"`
}

type PushConfig struct {
	MaxCommitsAhead      int  `json:"max_commits_ahead"`
	RequireCleanWorktree bool `json:"require_clean_worktree"`
}

type PRConfig struct {
	MaxFilesChanged int      `json:"max_files_changed"`
	MaxLinesChanged int      `json:"max_lines_changed"`
	RequireSections []string `json:"require_sections"`
	ForbidPhrases   []string `json:"forbid_phrases"`
}

type PathsConfig struct {
	HighRisk               []string       `json:"high_risk"`
	RequireTestsWhenChanged []RequireTests `json:"require_tests_when_changed"`
}

type RequireTests struct {
	Changed string   `json:"changed"`
	Tests   []string `json:"tests"`
}

type AIConfig struct {
	Enabled  bool     `json:"enabled"`
	Provider string   `json:"provider"`
	Checks   []string `json:"checks"`
}

// configCandidates lists file names searched, in priority order.
var configCandidates = []string{
	".safe-git.yml",
	".safe-git.yaml",
	"safe-git.yml",
	"safe-git.yaml",
}

// Find searches dir and its parents for a config file.
func Find(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		for _, name := range configCandidates {
			p := filepath.Join(abs, name)
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p, nil
			}
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", nil
		}
		abs = parent
	}
}

// Load finds and parses the config relative to dir. Returns Defaults() when
// no config file is present.
func Load(dir string) (*Config, error) {
	path, err := Find(dir)
	if err != nil {
		return nil, err
	}
	if path == "" {
		c := Defaults()
		return c, nil
	}
	return LoadFile(path)
}

// LoadFile parses a single config file.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := parseDocument(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	root := asMap(doc)
	if root == nil {
		return nil, fmt.Errorf("%s: expected a mapping at the top level", path)
	}
	cfg := Defaults()
	decode(root, cfg)
	if errs := cfg.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("%s: %s", path, strings.Join(errs, "; "))
	}
	return cfg, nil
}

func decode(root map[string]any, cfg *Config) {
	cfg.Version = getInt(root, "version")
	if m := getString(root, "mode"); m != "" {
		cfg.Mode = Mode(m)
	}
	if c := asMap(root["commit"]); c != nil {
		cfg.Commit.Convention = getString(c, "convention")
		if v := getInt(c, "max_subject_length"); v != 0 {
			cfg.Commit.MaxSubjectLength = v
		}
		cfg.Commit.RequireBodyForLargeDiff = getBool(c, "require_body_for_large_diff")
		if p := getStringSlice(c, "forbid_phrases"); p != nil {
			cfg.Commit.ForbidPhrases = p
		}
	}
	if b := asMap(root["branch"]); b != nil {
		if p := getStringSlice(b, "allowed_patterns"); p != nil {
			cfg.Branch.AllowedPatterns = p
		}
	}
	if p := asMap(root["push"]); p != nil {
		if v := getInt(p, "max_commits_ahead"); v != 0 {
			cfg.Push.MaxCommitsAhead = v
		}
		cfg.Push.RequireCleanWorktree = getBool(p, "require_clean_worktree")
	}
	if pr := asMap(root["pr"]); pr != nil {
		if v := getInt(pr, "max_files_changed"); v != 0 {
			cfg.PR.MaxFilesChanged = v
		}
		if v := getInt(pr, "max_lines_changed"); v != 0 {
			cfg.PR.MaxLinesChanged = v
		}
		if s := getStringSlice(pr, "require_sections"); s != nil {
			cfg.PR.RequireSections = s
		}
		if p := getStringSlice(pr, "forbid_phrases"); p != nil {
			cfg.PR.ForbidPhrases = p
		}
	}
	if paths := asMap(root["paths"]); paths != nil {
		if hr := getStringSlice(paths, "high_risk"); hr != nil {
			cfg.Paths.HighRisk = hr
		}
		if rt := getMapSlice(paths, "require_tests_when_changed"); rt != nil {
			cfg.Paths.RequireTestsWhenChanged = make([]RequireTests, 0, len(rt))
			for _, m := range rt {
				cfg.Paths.RequireTestsWhenChanged = append(cfg.Paths.RequireTestsWhenChanged, RequireTests{
					Changed: getString(m, "changed"),
					Tests:   getStringSlice(m, "tests"),
				})
			}
		}
	}
	if ai := asMap(root["ai"]); ai != nil {
		cfg.AI.Enabled = getBool(ai, "enabled")
		cfg.AI.Provider = getString(ai, "provider")
		if c := getStringSlice(ai, "checks"); c != nil {
			cfg.AI.Checks = c
		}
	}
}

// Defaults returns the safe built-in configuration used when no file exists.
func Defaults() *Config {
	return &Config{
		Version: 1,
		Mode:    ModeBlock,
		Commit: CommitConfig{
			Convention:       "conventional",
			MaxSubjectLength: 72,
			ForbidPhrases:    []string{"stuff", "misc", "changes", "wip"},
		},
		Branch: BranchConfig{
			AllowedPatterns: []string{"feature/*", "fix/*", "chore/*", "docs/*"},
		},
		Push: PushConfig{
			MaxCommitsAhead: 12,
		},
		PR: PRConfig{
			MaxFilesChanged: 25,
			MaxLinesChanged: 800,
			RequireSections: []string{"Summary", "Changes", "Testing", "Risk"},
			ForbidPhrases:   []string{"minor changes", "various fixes", "updated stuff", "AI generated"},
		},
		Paths: PathsConfig{
			HighRisk: []string{
				"migrations/**", "infra/**", ".github/workflows/**", "auth/**", "security/**",
			},
			RequireTestsWhenChanged: []RequireTests{
				{Changed: "src/**", Tests: []string{"tests/**", "**/*.test.*", "**/*.spec.*"}},
			},
		},
		AI: AIConfig{
			Enabled:  false,
			Provider: "none",
			Checks: []string{
				"commit_message_matches_diff",
				"pr_description_matches_diff",
				"risk_summary",
			},
		},
	}
}

// Validate reports configuration problems as a list of human-readable strings.
func (c *Config) Validate() []string {
	var errs []string
	switch c.Mode {
	case ModeOff, ModeWarn, ModeBlock, ModeStrict:
	default:
		errs = append(errs, fmt.Sprintf("invalid mode %q (want off|warn|block|strict)", c.Mode))
	}
	if c.Commit.MaxSubjectLength < 0 {
		errs = append(errs, "commit.max_subject_length must be >= 0")
	}
	if c.Push.MaxCommitsAhead < 0 {
		errs = append(errs, "push.max_commits_ahead must be >= 0")
	}
	if c.PR.MaxFilesChanged < 0 {
		errs = append(errs, "pr.max_files_changed must be >= 0")
	}
	if c.PR.MaxLinesChanged < 0 {
		errs = append(errs, "pr.max_lines_changed must be >= 0")
	}
	if c.AI.Enabled && c.AI.Provider == "" {
		errs = append(errs, "ai.provider must be set when ai.enabled is true")
	}
	return errs
}

// ErrNoConfig is returned when no config file can be found.
var ErrNoConfig = errors.New("no config file found")
