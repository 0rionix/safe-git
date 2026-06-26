# Rules

Rules return structured findings. Each finding has a stable ID, a severity
(`info` | `warn` | `error`), a human-readable message, an optional path/line,
and an optional suggestion.

## Severities

| Severity | Behavior |
| --- | --- |
| `info` | Never blocks. |
| `warn` | Does not block in `block` mode; blocks in `strict` mode. |
| `error` | Blocks in `block` and `strict` modes. |

## Commit rules

| ID | Severity | Description |
| --- | --- | --- |
| `commit.empty_message` | error | The commit message is empty. |
| `commit.format` | error | Subject does not match Conventional Commits. |
| `commit.subject_length` | error | Subject exceeds `max_subject_length`. |
| `commit.forbidden_phrase` | error | Message contains a forbidden vague phrase. |
| `commit.nothing_staged` | warn | Nothing is staged for commit. |

Example subject: `fix(parser): handle quotes in config`.

## Branch rules

| ID | Severity | Description |
| --- | --- | --- |
| `branch.empty` | error/warn | Could not determine branch (detached HEAD). |
| `branch.name_policy` | error | Branch matches no allowed pattern. |

## Push rules

| ID | Severity | Description |
| --- | --- | --- |
| `push.too_many_commits` | error | Commits ahead exceed `max_commits_ahead`. |
| `push.dirty_worktree` | error | Worktree dirty while `require_clean_worktree` is on. |

## PR rules

| ID | Severity | Description |
| --- | --- | --- |
| `pr.title_empty` | error | PR title is empty. |
| `pr.title_low_information` | error | Title is too vague (< 3 words). |
| `pr.empty_body` | error | PR body is empty. |
| `pr.low_information` | error | PR body is too short to be useful. |
| `pr.missing_section` | error | A required `##` section is missing. |
| `pr.forbidden_phrase` | error | Title or body contains a forbidden phrase. |
| `pr.too_large` | error | File or line count exceeds configured limits. |
| `pr.high_risk_path` | warn | A high-risk path was changed. |
| `pr.missing_tests` | warn | Source changed without matching tests. |
| `pr.body_unresolved` | warn | Body could not be inspected before creation. |

## Override

Any blocking finding can be bypassed with an explicit flag:

```bash
safe-git commit --allow-unsafe --reason "hotfix"
safe-gh pr create --allow-unsafe --reason "approved split PR"
```

The bypass flag is never forwarded to the underlying command, and a warning is
always printed.
