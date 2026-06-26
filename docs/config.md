# Configuration

`safe-git` loads configuration from the first matching file found by searching
the current directory and then each parent directory:

1. `.safe-git.yml`
2. `.safe-git.yaml`
3. `safe-git.yml`
4. `safe-git.yaml`

If no file is found, safe built-in defaults are used (see `config.Defaults`).

## Top-level fields

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `version` | int | `1` | Config schema version. |
| `mode` | string | `block` | Enforcement mode: `off`, `warn`, `block`, `strict`. |
| `commit` | map | — | Commit-message rules. |
| `branch` | map | — | Branch naming policy. |
| `push` | map | — | Push guards. |
| `pr` | map | — | Pull-request rules. |
| `paths` | map | — | High-risk and test-requirement path globs. |
| `ai` | map | — | Optional AI semantic checks (disabled by default). |

## Modes

- `off` — no rules run.
- `warn` — findings are reported but never block.
- `block` — `error` findings block; `warn` findings do not.
- `strict` — both `error` and `warn` findings block.

## `commit`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `convention` | string | `conventional` | Set empty to skip format checks. |
| `max_subject_length` | int | `72` | `0` disables the check. |
| `require_body_for_large_diff` | bool | `false` | Reserved for future use. |
| `forbid_phrases` | []string | `stuff, misc, changes, wip` | Case-insensitive. |

## `branch`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `allowed_patterns` | []string | `feature/* fix/* chore/* docs/*` | Glob patterns the branch must match. |

## `push`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `max_commits_ahead` | int | `12` | `0` disables. |
| `require_clean_worktree` | bool | `false` | Block push on dirty worktree. |

## `pr`

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `max_files_changed` | int | `25` | `0` disables. |
| `max_lines_changed` | int | `800` | `0` disables. |
| `require_sections` | []string | `Summary Changes Testing Risk` | Required level-2 (`##`) headers. |
| `forbid_phrases` | []string | — | Case-insensitive title/body phrases. |

## `paths`

Glob syntax: `**` crosses `/`, `*` does not, `?` matches one non-`/` char.

```yaml
paths:
  high_risk:
    - "migrations/**"
  require_tests_when_changed:
    - changed: "src/**"
      tests:
        - "tests/**"
        - "**/*.test.*"
```

## `ai`

AI is **disabled by default**. Enabling an external provider may send diff
content off the machine.

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Master switch. |
| `provider` | string | `none` | e.g. `ollama`, `openai`. |
| `checks` | []string | — | Semantic checks to run. |

See [`docs/ai.md`](ai.md).

## Validation

Unknown keys are tolerated. Invalid values (e.g. an unsupported `mode`) are
reported as configuration errors and prevent the command from running.
