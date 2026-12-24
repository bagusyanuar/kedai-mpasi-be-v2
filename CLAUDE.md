# Claude Code Entry Point

The canonical project instructions live in [AGENTS.md](AGENTS.md); rules and skills live in `.agents/`.
This file only bridges them into Claude Code. Do not duplicate content here: edit `AGENTS.md` or `.agents/**` instead.

- **Skills**: `.claude/skills` is a symlink to `.agents/skills`, so every `.agents/skills/<name>/SKILL.md` is a native Claude Code skill.
- **On-demand rules** (`trigger: model_decision`): read the matching file from the index in `AGENTS.md` before working in that area.
- **Always-on rules** (`trigger: always_on`) are imported below so they load every session.

@.agents/rules/architecture.md
@.agents/rules/error-handling.md
@.agents/rules/response.md
@.agents/rules/validation.md
@.agents/rules/tooling.md
@.agents/rules/graphify.md
