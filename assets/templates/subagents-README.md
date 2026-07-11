# Directed Contexts Index

<!-- Must agree exactly with the routing tables in the root AGENTS.md. -->

Bounded ownership contexts for {REPO_NAME}. Each file below is a context
module an agent loads inline for focused work or uses to scope an isolated
subagent for complex work. See the root [AGENTS.md](../AGENTS.md) for routing
rules; the pattern is defined by
[directed-contexts](https://github.com/TGPSKI/directed-contexts).

## Primary contexts

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-{DOMAIN}.md](AGENTS-{DOMAIN}.md) | domain | {ONE_SENTENCE_BOUNDARY_DEFINITION} |

## Policy overlays

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-{POLICY}.md](AGENTS-{POLICY}.md) | policy | {ONE_SENTENCE_CONCERN_DEFINITION} |

## Validation

```bash
go run {CONTEXTCTL_PATH} check  --repo .
go run {CONTEXTCTL_PATH} routes --repo . --cases .subagents/route-cases.json
```
