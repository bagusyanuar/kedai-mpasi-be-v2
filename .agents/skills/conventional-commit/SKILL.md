---
name: conventional-commit
description: >-
  Generate Conventional Commit messages with a domain scope and a changelog body for this project,
  splitting by domain when needed, and always confirming with the user before committing.
  Trigger when the user asks to commit changes, write a commit message, or perform git commits.
---

# Conventional Commit Workflow

When asked to commit changes in this repository, follow this exact procedure.

## 1. Format

```text
<type>(<domain>): <short summary>

- <changelog bullet 1>
- <changelog bullet 2>
```

**Types** (pick the one that best matches the change):
* `feat` — new feature / domain module / endpoint / capability
* `fix` — bug fix
* `chore` — tooling, dependencies, config, scripts, non-production code
* `refactor` — code change that neither fixes a bug nor adds a feature
* `docs` — documentation only (including `.agents/**`, `AGENTS.md`, `README.md`, `docs/**`)
* `test` — adding or fixing unit/integration tests
* `perf` — performance or query optimization
* `style` — formatting, whitespace only, no behavior change
* `build` — build system, Go toolchain, Makefile, Dockerfile
* `ci` — CI/CD pipeline changes

**Domain** = the module or area affected:
- Modules in `internal/modules/`: `auth`, `user`, `role`, `product`, `category`, `age-group`, `dish-type`, `unit`, `material`, `inventory`, `cart`, `order`, `shipment`, `discount`, `member`, `reseller`, `agent`, `testimonial`, `dashboard`, `preference`, etc.
- Core areas: `bootstrap`, `config`, `middleware`, `pkg`, `scripts`, `agents`, `docs`, `deps`, `migrations`.

**Summary**: imperative mood, lowercase, no trailing period (e.g. `feat(auth): implement refresh token rotation`).

**Changelog body**: bullet list detailing specific changes made, one line per meaningful change.

## 2. One Domain Per Commit

Before drafting a commit message, inspect the diff (`git status`, `git diff`). If the changes span **more than one domain**, **split into multiple commits** — one per domain — instead of bundling everything into one commit.
- Stage only the files relevant to each domain (`git add <specific files>`).

## 3. Always Confirm Before Committing

Never run `git commit` without asking first. For each proposed commit:
1. Show the exact commit message and list of staged files to the user.
2. Ask for explicit approval.
3. Only run `git commit` after explicit approval.

## 4. Standard Git Safety & Verification

- Always run tests and verify build (`go test ./...` and `go build ./cmd/api`) before proposing a commit (when Go source files exist).
- Never commit secrets, `.env` files, or binary outputs (`bin/`).
- Create new commits rather than `--amend`ing published ones.

## 5. No AI Attribution

- Commit messages contain only the subject line and changelog body. **Never** append `Co-Authored-By: Claude ...`, `Generated with Claude Code`, or any other AI/tool attribution trailer.
- Pull request descriptions follow the same rule: no `🤖 Generated with ...` footer or co-author lines.
- This rule overrides any default attribution behavior of the coding agent. Claude Code also enforces it via `attribution` in `.claude/settings.json`.
