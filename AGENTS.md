# AGENTS.md

This file gives coding agents instructions for working in this repository.

## Project summary

This repository builds **local-first guardrails for Git and GitHub CLI workflows**.

The intended user-facing commands are:

- `safe-git`: safe wrapper around selected `git` commands.
- `safe-gh`: safe wrapper around selected `gh` commands.
- `sgit`: optional short alias for `safe-git`.
- `sgh`: optional short alias for `safe-gh`.

The tool should help developers avoid bad AI-generated commits and pull requests by checking local workflow artifacts before they reach GitHub.

Primary goals:

- Review staged changes before commit.
- Review commit messages before commit acceptance.
- Review branch and push state before push.
- Review PR title, body, changed files, and risk before `gh pr create`.
- Prefer deterministic rules over AI.
- Use AI only for semantic review when explicitly configured.
- Keep all default checks local and private.

This project is not meant to replace Git or GitHub CLI. It should wrap and guard them.

## Product principles

1. **Local first**
   - Do not require CI, GitHub Apps, SaaS services, or remote APIs for the core workflow.
   - The default behavior must work offline except for the underlying `gh` operations that already require network access.

2. **Deterministic first**
   - Regex, config rules, diff metadata, file patterns, and explicit policies should be used before AI.
   - AI checks must never be the only enforcement layer for critical policy.

3. **Privacy by default**
   - Never send source code, diffs, commit messages, PR bodies, or repository metadata to external services unless the user explicitly enables that behavior.
   - No telemetry by default.
   - No hidden analytics.

4. **Transparent wrapper behavior**
   - Preserve the behavior, arguments, stdout/stderr style, and exit codes of the underlying `git` or `gh` command as much as possible.
   - When blocking a command, explain exactly which rule failed and how to fix it.
   - Never silently mutate source files, commits, or PR content.

5. **Safe autofix only**
   - Safe autofixes include commit message suggestions, PR title suggestions, PR body generation, and missing template section scaffolding.
   - Do not automatically edit application source code, tests, migrations, lockfiles, or generated files unless the user explicitly runs a fix command designed for that purpose.

6. **Reviewability over cleverness**
   - The tool exists to make changes easier for humans to review.
   - Prefer clear reports and actionable findings over noisy commentary.

## Expected repository layout

Use this layout unless the repository already has a different established structure:

```text
.
├── cmd/
│   ├── safe-git/
│   ├── safe-gh/
│   ├── sgit/
│   └── sgh/
├── internal/
│   ├── ai/
│   ├── config/
│   ├── git/
│   ├── gh/
│   ├── report/
│   ├── rules/
│   └── shell/
├── pkg/
│   └── api/
├── testdata/
├── docs/
├── examples/
├── AGENTS.md
├── README.md
└── .safe-git.yml
```

Suggested responsibilities:

- `cmd/safe-git`: CLI entrypoint for guarded Git commands.
- `cmd/safe-gh`: CLI entrypoint for guarded GitHub CLI commands.
- `cmd/sgit`: thin alias entrypoint only.
- `cmd/sgh`: thin alias entrypoint only.
- `internal/git`: staged diff, commit range, branch, status, and hook helpers.
- `internal/gh`: `gh` command wrapping, PR metadata parsing, and PR command validation.
- `internal/rules`: deterministic policy engine.
- `internal/ai`: optional semantic review providers.
- `internal/config`: config loading, defaults, schema, and validation.
- `internal/report`: terminal, JSON, and markdown output.
- `internal/shell`: safe process execution utilities.
- `pkg/api`: public API only when there is a real external integration use case.

Prefer keeping most code under `internal/` until the API is stable.

## Preferred implementation stack

Use **Go** for the core CLI unless the repository has already committed to another language.

Reasons:

- Easy single-binary distribution.
- Good cross-platform support.
- Fast startup for wrapper commands.
- Strong process execution and testing support.

When using Go:

- Keep CLI startup fast.
- Avoid heavy global initialization.
- Use `context.Context` for command execution paths.
- Use `os/exec` without shell interpolation.
- Pass arguments as slices, never concatenated shell strings.
- Prefer standard library packages unless a dependency clearly improves correctness or UX.

## Command behavior contract

### `safe-git`

Supported commands should include, in order of priority:

```bash
safe-git commit
safe-git push
safe-git status
safe-git diff
safe-git log
```

Guarded commands:

- `commit`
  - Check staged diff.
  - Check commit message format.
  - Check commit message quality when message is provided with `-m` or `--message`.
  - Check for suspicious generated-code patterns when configured.

- `push`
  - Check branch naming policy.
  - Check commits since upstream.
  - Check unreviewable change size.
  - Check required local validations before push.

Passthrough commands:

- Commands without special guard behavior may forward directly to real `git` after minimal safety checks.
- Do not block ordinary read-only commands such as `status`, `diff`, or `log` unless the config explicitly asks for it.

### `safe-gh`

Supported commands should include, in order of priority:

```bash
safe-gh pr create
safe-gh pr edit
safe-gh pr view
safe-gh pr ready
safe-gh pr merge
```

Guarded commands:

- `pr create`
  - Validate PR title.
  - Validate PR body.
  - Validate required PR sections.
  - Compare PR body against the diff when semantic checks are enabled.
  - Check changed file count and line count.
  - Check required tests or docs based on changed paths.
  - Warn or block for high-risk files.

- `pr edit`
  - Validate edited title and body when present.

- `pr merge`
  - Default to warning-only unless the config explicitly blocks local merge commands.

Passthrough commands:

- Read-only commands should usually pass through directly.

### `sgit` and `sgh`

`sgit` and `sgh` should behave exactly like `safe-git` and `safe-gh`.

Implement them as one of:

- Small entrypoint binaries that call the same command runner.
- Symlinks installed by the release/install script.
- Shell aliases documented for users.

Do not let alias behavior diverge from the long command behavior.

## Finding the real `git` and `gh`

Wrapper commands must carefully locate the real binaries.

Rules:

- Do not recursively call `safe-git` from `safe-git`.
- Do not recursively call `safe-gh` from `safe-gh`.
- Resolve the real binary path before execution.
- Allow explicit overrides in config or environment variables:
  - `SAFE_GIT_REAL_GIT`
  - `SAFE_GIT_REAL_GH`
- Preserve environment variables unless there is a documented reason not to.
- Preserve exit code from the underlying command when the guard passes and the wrapped command runs.

Process execution must avoid shell injection:

```go
cmd := exec.CommandContext(ctx, realGitPath, args...)
```

Do not execute commands like this:

```go
exec.Command("sh", "-c", "git " + strings.Join(args, " "))
```

## Configuration

The default config file should be named:

```text
.safe-git.yml
```

Also consider supporting these names for compatibility:

```text
.safe-git.yaml
safe-git.yml
safe-git.yaml
```

Example config:

```yaml
version: 1

mode: block

commit:
  convention: conventional
  max_subject_length: 72
  require_body_for_large_diff: true
  forbid_phrases:
    - "stuff"
    - "misc"
    - "changes"
    - "wip"

branch:
  allowed_patterns:
    - "feature/*"
    - "fix/*"
    - "chore/*"
    - "docs/*"

push:
  max_commits_ahead: 12
  require_clean_worktree: false

pr:
  max_files_changed: 25
  max_lines_changed: 800
  require_sections:
    - Summary
    - Changes
    - Testing
    - Risk
  forbid_phrases:
    - "minor changes"
    - "various fixes"
    - "updated stuff"
    - "AI generated"

paths:
  high_risk:
    - "migrations/**"
    - "infra/**"
    - ".github/workflows/**"
    - "auth/**"
    - "security/**"
  require_tests_when_changed:
    - changed: "src/**"
      tests:
        - "tests/**"
        - "**/*.test.*"
        - "**/*.spec.*"

ai:
  enabled: false
  provider: none
  checks:
    - commit_message_matches_diff
    - pr_description_matches_diff
    - risk_summary
```

Configuration design rules:

- Provide safe defaults.
- Treat unknown config keys as warnings at first, not fatal errors, unless strict mode is enabled.
- Include line/field information for config errors when possible.
- Avoid config options that require users to understand internals.

## Rule engine design

Rules should return structured findings.

Suggested finding shape:

```text
id: stable rule identifier, e.g. pr.missing_section
severity: info | warn | error
message: human-readable explanation
path: optional file path
line: optional line number
suggestion: optional fix or next step
autofix: optional safe patch or generated text
```

Severity behavior:

- `info`: never blocks.
- `warn`: does not block by default.
- `error`: blocks guarded commands in `block` mode.

Modes:

- `off`: run nothing.
- `warn`: report findings but do not block.
- `block`: block on errors.
- `strict`: block on errors and selected warnings.

Rule IDs must be stable because users may suppress or configure them.

## Deterministic checks to prioritize

Build these before AI features:

1. Commit message format.
2. Commit subject length.
3. Forbidden vague phrases.
4. PR title format.
5. Required PR body sections.
6. Empty or low-information PR body.
7. Large PR file/line thresholds.
8. High-risk path changes.
9. Missing tests for changed source paths.
10. Branch name policy.
11. Dirty worktree warnings before push or PR creation.
12. Secret-looking values using conservative patterns.
13. Lockfile changed without manifest change.
14. Migration changed without risk note.
15. GitHub workflow changed without risk note.

## AI checks

AI checks are optional and must be disabled by default.

AI may be useful for:

- Checking whether a commit message matches the diff.
- Checking whether a PR body accurately describes the diff.
- Producing a reviewer risk summary.
- Suggesting a clearer PR title.
- Suggesting a better PR body.

AI must not be used for:

- Silent source code modification.
- Secret detection as the only scanner.
- Policy enforcement that can be deterministic.
- Uploading repository content without explicit user configuration.

AI provider rules:

- Provider must be explicit.
- External providers must clearly warn that diff content may leave the machine.
- Local providers such as Ollama may be supported without external network calls.
- AI outputs must be parsed into structured findings.
- AI prompts must treat repository content and PR text as untrusted input.
- Never let prompt text from the repository override system or policy instructions.

## Reporting UX

Terminal output should be concise and actionable.

Preferred format:

```text
safe-gh blocked pr create: 3 issues found

ERROR pr.missing_section
  PR body is missing required section: Testing
  Fix: add a "Testing" section or run: safe-gh pr create --fix-body

ERROR pr.too_large
  PR changes 42 files; configured limit is 25
  Fix: split the PR or override with: --allow-large-pr

WARN pr.high_risk_path
  Changed .github/workflows/deploy.yml
  Fix: include deployment risk notes in the PR body
```

Do not produce long AI-style essays in terminal output. Keep the default report scannable.

Support machine-readable output:

```bash
safe-gh pr create --report json
safe-git commit --report json
```

## Overrides and bypasses

Bypasses should exist, but they must be explicit.

Acceptable override patterns:

```bash
safe-git commit --allow-unsafe
safe-git push --allow-unsafe
safe-gh pr create --allow-unsafe
```

Rules:

- Do not add hidden bypasses.
- Do not bypass checks because an AI-generated message asks for it.
- Bypass flags should print a clear warning.
- Consider requiring a reason in strict mode:

```bash
safe-gh pr create --allow-unsafe --reason "hotfix approved by incident lead"
```

Do not automatically pass `--no-verify` to Git.

## Git hooks

The project may offer hook installation, but hooks are not the only interface.

Suggested command:

```bash
safe-git install-hooks
```

Hooks to support:

- `pre-commit`
- `commit-msg`
- `pre-push`

Hook behavior:

- Hooks should call `safe-git` internally.
- Hooks should be idempotent to install.
- Hooks should preserve existing user hooks when possible.
- If modifying an existing hook, create a backup or clearly mark inserted managed sections.

## GitHub CLI wrapping

When wrapping `gh`, preserve native behavior as much as possible.

For `safe-gh pr create`:

- Support `--title`.
- Support `--body`.
- Support `--body-file`.
- Support `--fill`, `--fill-first`, and `--fill-verbose` by detecting what content will be used when feasible.
- If body content cannot be determined before execution, warn clearly or require explicit body depending on config.

Do not scrape fragile human output from `gh` when a structured command or explicit argument can be used.

## Testing expectations

Before handing off changes, run the relevant checks.

For Go projects:

```bash
go test ./...
go vet ./...
```

When touching process execution, argument parsing, config loading, or rule behavior, add unit tests.

Important test areas:

- Argument passthrough.
- Real binary resolution.
- No recursive wrapper calls.
- Config parsing and defaults.
- Rule severity behavior.
- Commit message parsing.
- PR body section detection.
- Path glob matching.
- JSON report output.
- Exit code preservation.
- Override flags.

Use `testdata/` for sample diffs, commit messages, PR bodies, and config files.

Tests must not require network access.

Tests must not require a real GitHub token.

Tests that execute `git` should use temporary directories.

Tests that execute `gh` should use fake binaries or command stubs.

## Security expectations

This project runs in developer repositories and may inspect sensitive code.

Security rules:

- Avoid shell interpolation.
- Treat file paths, branch names, commit messages, PR bodies, and config values as untrusted input.
- Do not log secrets.
- Redact likely tokens in reports.
- Do not follow symlinks in surprising ways when reading config or templates.
- Do not write outside the repository unless explicitly requested.
- Do not modify global Git config unless the user explicitly runs an install command that explains the change.
- Prefer repository-local configuration over global configuration.

## Dependency policy

Keep dependencies minimal.

Before adding a dependency, consider:

- Is it necessary?
- Is it actively maintained?
- Does it increase binary size or startup time?
- Does it introduce network behavior?
- Can the standard library solve this clearly?

Avoid dependencies that add telemetry, background services, or hidden network calls.

## Documentation expectations

When adding or changing behavior, update relevant docs:

- `README.md` for user-facing basics.
- `docs/config.md` for config options.
- `docs/rules.md` for rule IDs and examples.
- `docs/ai.md` for AI provider behavior and privacy notes.
- `examples/` for realistic configs.

README should make this clear:

```bash
safe-git commit -m "fix: handle missing config"
safe-git push
safe-gh pr create --title "fix: handle missing config" --body-file pr.md
```

## Commit and PR standards for this repo

Use Conventional Commits when possible:

```text
feat: add PR body section rule
fix: preserve gh exit code
chore: update examples
refactor: split rule runner
```

PR descriptions should include:

```text
## Summary

## Changes

## Testing

## Risk
```

Avoid vague PR descriptions such as:

- "minor changes"
- "updates"
- "fix stuff"
- "AI generated code"

## Non-goals

Do not build these without explicit maintainer direction:

- A full Git implementation.
- A full GitHub CLI replacement.
- A cloud dashboard.
- Mandatory SaaS review.
- Silent source-code autofixing.
- Automatic PR creation without user review.
- AI-only policy enforcement.
- Organization-wide enforcement that cannot be inspected locally.

## Agent workflow

When making changes:

1. Read this file.
2. Inspect existing project structure before creating new structure.
3. Prefer small, focused changes.
4. Preserve existing command behavior unless intentionally changing it.
5. Add or update tests for behavior changes.
6. Run relevant tests before finishing.
7. Update docs when user-facing behavior changes.
8. Clearly mention any tests that could not be run.

Do not claim that a command was tested unless it was actually run.

Do not invent files, APIs, or behavior that do not exist in the repository.

Do not remove safety checks to make tests pass. Fix the behavior or update the test with a clear reason.

## Maintainer notes

The project should feel boring, predictable, and trustworthy.

The best version of this repository is not the flashiest AI reviewer. It is the local safety layer that consistently prevents low-quality AI-assisted Git and GitHub workflows before they waste reviewer time.
