# AGENTS.md

Instructions for a coding agent working in this repository, or using what is in it.

## What this is

Skills, a plugin and clients for the free API and MCP servers of [ciromaciel.click](https://ciromaciel.click/developers).

| Path | What it is |
|---|---|
| `skills/<name>/SKILL.md` | One skill per job, in the Agent Skills format |
| `plugin.json`, `mcp.json` | The plugin, in the Agent Plugins format 1.1.0 |
| `.claude-plugin/`, `.mcp.json` | The same plugin for Claude Code |
| `clients/js`, `clients/go`, `clients/python` | API clients with no dependencies |

## Using the API from another project

- The contract is https://ciromaciel.click/openapi.json. Read it instead of guessing a field.
- Start without a key: 60 requests a minute. Get a free key, with no person involved, by following https://ciromaciel.click/auth.md
- Test against `https://api.ciromaciel.click/sandbox/v1/…`. It returns fixed examples and runs nothing.
- On an error, read `code` and follow `resolution`. Retry only on 429, 500 and 502.
- Send an `Idempotency-Key` on a POST you may retry.

## Changing this repository

- Run `node scripts/check.mjs`, `node --test clients/js`, `python3 -m unittest discover clients/python` and `go test ./...` in `clients/go` before a commit. The client tests call the sandbox, so they need the network.
- The three clients have the same methods. A change in one goes to the other two.
- No dependencies in the clients.
- A skill says when to use it in `description`, in the words a person would use.
- Commits: `type(scope): imperative sentence, lowercase, no period`.
