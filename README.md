```
 ██████     ██    ██████  ██████     ██████  ██  ██████
██         ████   ██      ██        ██       ██    ██
 ██████   ██  ██  █████   █████     ██  ███  ██    ██
      ██ ████████ ██      ██        ██   ██  ██    ██
 ██████  ██    ██ ██      ██████     ██████  ██    ██
```

**Local-first guardrails for Git and GitHub CLI workflows.**

`safe-git` and `safe-gh` are safe wrappers around selected `git` and `gh`
commands. They check local workflow artifacts — staged diffs, commit messages,
branch names, PR titles and bodies — *before* they reach GitHub, so that bad
AI-generated commits and pull requests are caught early.

- **Local first**: works offline. No CI, SaaS, or remote API required.
- **Deterministic first**: regex, config rules, and path globs before any AI.
- **Privacy by default**: nothing leaves your machine unless you explicitly
  enable an AI provider.
- **Transparent wrapper**: arguments, exit codes, and stdout/stderr of the
  underlying `git`/`gh` are preserved when checks pass.

## Why does this exist?

AI coding agents (Claude Code, Cursor, Copilot, opencode, and friends) write a
lot of code very fast — and just as fast they write a lot of **bad commits and
PRs**. The damage usually shows up in the Git/GitHub layer, not in the code
itself:

- **Vague, low-information commits.** Agents love messages like
  `chore: updates`, `fix: various changes`, or `wip`. These land in `main` and
  become unreadable history forever.
- **Bloated or off-target PRs.** An agent told to "fix the bug" often sweeps
  through unrelated files, reformats code, regenerates lockfiles, and touches
  high-risk paths (migrations, workflows, auth) without saying so. The PR body
  then says `minor changes`.
- **Missing context for reviewers.** The PR body never explains *what* changed,
  *why*, or *how it was tested*, so humans have to reverse-engineer the diff
  themselves.

### "Just put the rules in the agent's prompt" doesn't work

A lot of teams try to solve this by adding rules to `AGENTS.md`, system prompts,
or `.cursorrules`. That helps, but it is **not a guarantee**:

- **Agents forget.** Long-running sessions drift. Instructions given in the
  prompt are overridden, ignored, or "optimized away" once the context window
  fills up.
- **Prompts are advisory, not enforced.** A prompt is a polite request. There is
  no hard stop between the agent deciding `git commit -m "stuff"` and that
  commit existing in your history.
- **Different agents, different prompts.** Every tool has its own rules file
  format and its own obedience level. You end up maintaining the same policy in
  five places, none of which is actually enforced.

`safe-git` puts the guardrail **where the action happens** — on the `git` and
`gh` commands themselves. The agent can forget the rules, ignore the rules, or
use a different tool entirely; the commit still won't be created until it passes
your deterministic policy. Prompt instructions tell the agent what you *want*;
`safe-git` enforces what you *require*.

### Bulk AI output is hard to review

A human reviewing AI-generated code faces a wall of changes that all look
plausible at a glance. Reviewing every line is exhausting and doesn't scale.
`safe-git` narrows the review surface by catching the predictable failure
patterns *before* a human ever sees the PR:

- Commit messages that don't follow Conventional Commits or exceed subject
  length.
- PR bodies missing required sections (`Summary`, `Changes`, `Testing`, `Risk`).
- Forbidden vague phrases (`minor changes`, `various fixes`, `AI generated`).
- High-risk paths changed without a risk note (migrations, CI workflows, auth,
  security).
- Source changes with no corresponding test changes.
- Overly large PRs (file/line count) that should be split.

The deterministic checks act as a **first reviewer** that never tires, never
rubber-stamps, and never lets an `--allow-unsafe` through silently. By the time
a human reviews, the easy problems are already gone.

### Safe path to full automation

Many teams want to let agents open PRs or even merge them autonomously. Today
that is risky because there is no local checkpoint between "the agent ran a
command" and "it affected the remote."

`safe-git` gives you that checkpoint. Because policy is enforced at the wrapper
layer — not in the agent's head — you can let an agent run end-to-end while
keeping hard guarantees:

- Block bad commit messages locally, before `git commit` ever returns success.
- Block pushes on the wrong branch, or with too many unreviewed commits.
- Block `gh pr create` when the title, body, or diff fails policy.
- Allow a human (or another agent step) to bless an override with an explicit
  `--reason`.

This is what makes "agentic coding you can actually trust" possible: the agent
stays fast and autonomous, and `safe-git` is the boring, predictable boundary
that catches the moments where fast turns into reckless.

## Install

### One command

**Linux / macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/0rionix/safe-git/main/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/0rionix/safe-git/main/install.ps1 | iex
```

The installer downloads the latest prebuilt release (no Go required) and places
`safe-git`, `safe-gh`, `sgit`, and `sgh` on your `PATH`. If no prebuilt asset
exists for your platform, it transparently falls back to `go install`.

Options (env vars): `VERSION` (a specific tag), `BINDIR` (install dir),
`REPO` (owner/repo).

### From source / Go

```bash
go install github.com/0rionix/safe-git/cmd/safe-git@latest
go install github.com/0rionix/safe-git/cmd/safe-gh@latest
go install github.com/0rionix/safe-git/cmd/sgit@latest      # short alias
go install github.com/0rionix/safe-git/cmd/sgh@latest       # short alias
```

Or clone and run `make install`. Each command is a single self-contained binary
with no runtime dependency.

## Usage

```bash
safe-git commit -m "fix: handle missing config"
safe-git push
safe-gh pr create --title "fix: handle missing config" --body-file pr.md
```

### Guarded commands

| Command | Checks |
| --- | --- |
| `safe-git commit` | staged diff, Conventional Commits format, subject length, forbidden vague phrases |
| `safe-git push` | branch naming policy, commits-ahead limit, dirty worktree |
| `safe-gh pr create` / `pr edit` | title quality, required body sections, forbidden phrases, file/line limits, high-risk paths, missing tests |
| `safe-gh pr merge` | warning-only passthrough |

Other commands (e.g. `status`, `diff`, `log`, `pr view`) pass straight through to
the real binary after minimal safety checks.

## Bypassing checks

Bypasses are explicit and always print a warning:

```bash
safe-git commit --allow-unsafe --reason "hotfix approved by incident lead"
safe-gh pr create --allow-unsafe --reason "splitting a legacy mega-PR"
```

`--allow-unsafe` is never forwarded to the underlying command.

## Machine-readable output

```bash
safe-git commit --report json
safe-gh pr create --report json
```

## Configuration

`safe-git` searches for a config file (`.safe-git.yml`, `.safe-git.yaml`,
`safe-git.yml`, or `safe-git.yaml`) in the current directory and its parents,
falling back to safe built-in defaults. See [`examples/safe-git.yml`](examples/safe-git.yml)
and [`docs/config.md`](docs/config.md).

```yaml
version: 1
mode: block              # off | warn | block | strict
commit:
  convention: conventional
  max_subject_length: 72
  forbid_phrases: ["stuff", "wip"]
branch:
  allowed_patterns: ["feature/*", "fix/*"]
pr:
  max_files_changed: 25
  require_sections: [Summary, Changes, Testing, Risk]
```

### Modes

- `off` — run nothing.
- `warn` — report findings but never block.
- `block` — block on errors (default).
- `strict` — block on errors and warnings.

## How it finds the real `git` / `gh`

The wrapper resolves the real binary via `PATH`, skipping its own names so it
never calls itself recursively. Override with:

- `SAFE_GIT_REAL_GIT` — path to the real `git`
- `SAFE_GIT_REAL_GH` — path to the real `gh`

## Git hooks

```bash
safe-git install-hooks
```

Installs `pre-commit`, `commit-msg`, and `pre-push` hooks that call `safe-git`
internally. Installation is idempotent.

## Development

```bash
go build ./...
go test ./...
go vet ./...
```

See [`AGENTS.md`](AGENTS.md) for the full design and product principles.
