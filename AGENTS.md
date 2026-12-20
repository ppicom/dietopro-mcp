If AGENTS.local.md exists, read it before starting any task and follow its instructions. Skip this only if its contents are already in your context.

dietopro-mcp will be a read-only MCP (Model Context Protocol) server for the user's diet plan in the Dietopro Pacientes app. Its API was reverse-engineered from the Android app.

## Where to start

- `docs/agent-prompt-mcp-server.md` is the full brief for building the server in Go.
- `docs/api.md` lists the confirmed endpoints and the shape of the plan response. `docs/findings.md` has the reverse-engineering notes.
- These docs, the Python client in `dietopro/` and the capture scripts in `tools/` exist only on the user's machine. They aren't in git.

## Git

- `.gitignore` is an allow-list: git ignores every file unless a `!` line allows it. To track a new file or folder, add a `!` line for it. Never loosen the rules for `apk/`, `capture/`, `.secrets/`, `*.local.md` or `.env*`.
- `.secrets/tokens.json` holds the user's Dietopro tokens. Never print, log or commit them.

## Skills

Put shared skills in `.claude/skills/`. `.agents/skills` points at the same folder, so Claude Code and Codex both find them.
