# Directed Contexts Index

Bounded ownership contexts for abductive-triage. Each file below is a context
module an agent loads inline for focused work or uses to scope an isolated
subagent for complex work. See the root [AGENTS.md](../AGENTS.md) for routing
rules; the pattern is defined by
[directed-contexts](https://github.com/TGPSKI/directed-contexts).

## Primary contexts

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-METHODOLOGY.md](AGENTS-METHODOLOGY.md) | domain | The abductive reasoning methodology: tiers, evidence hierarchy, and the skill entry point. |
| [AGENTS-TEMPLATES.md](AGENTS-TEMPLATES.md) | domain | Reusable investigation workflow skeletons under templates/. |
| [AGENTS-EXAMPLES.md](AGENTS-EXAMPLES.md) | domain | Worked investigation examples under examples/. |
| [AGENTS-QUALITY.md](AGENTS-QUALITY.md) | domain | Reader-facing repository surfaces: README and licensing. |

## Policy overlays

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-EVIDENCE-INTEGRITY.md](AGENTS-EVIDENCE-INTEGRITY.md) | policy | Evidence labels, the coordinate gate, and artifact integrity across all contexts. |

## Validation

```bash
go run scripts/contextctl.go check  --repo . 
go run scripts/contextctl.go routes --repo . --cases .subagents/route-cases.json
```
