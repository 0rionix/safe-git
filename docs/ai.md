# AI checks

AI checks are **optional and disabled by default.** Deterministic rules always
run first and are the only enforcement layer for critical policy.

## Principles

- AI must never be the only scanner for secrets.
- AI must never be the only layer for policy that can be deterministic.
- Repository content and PR text are treated as **untrusted input** to prompts;
  prompt text can never override system or policy instructions.
- External providers may send diff content off the machine — this is always
  surfaced to the user before it happens.

## Configuration

```yaml
ai:
  enabled: true
  provider: ollama        # or another explicit provider
  checks:
    - commit_message_matches_diff
    - pr_description_matches_diff
    - risk_summary
```

`ai.enabled: true` with `ai.provider` empty is a configuration error.

## Supported check kinds (planned)

| Check | Description |
| --- | --- |
| `commit_message_matches_diff` | Does the commit message describe the actual diff? |
| `pr_description_matches_diff` | Does the PR body accurately describe the diff? |
| `risk_summary` | Produce a reviewer-facing risk summary. |

## Providers

- **Local providers** (e.g. `ollama`) may be used without external network calls.
- **External providers** must clearly warn that diff content may leave the
  machine.

> The current implementation provides the deterministic foundation and the
> configuration surface for AI. Provider integrations are added incrementally
> and remain off by default.
