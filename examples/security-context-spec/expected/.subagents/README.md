# Directed Contexts Index

Bounded ownership contexts for security-context-spec. Each file below is a
context module an agent loads inline for focused work or uses to scope an
isolated subagent for complex work. See the root [AGENTS.md](../AGENTS.md)
for routing rules; the pattern is defined by
[directed-contexts](https://github.com/TGPSKI/directed-contexts).

## Primary contexts

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-SPEC.md](AGENTS-SPEC.md) | domain | The versioned specification documents under spec/. |
| [AGENTS-SCHEMA.md](AGENTS-SCHEMA.md) | domain | The JSON Schema and the example files that instantiate it. |
| [AGENTS-GENERATOR.md](AGENTS-GENERATOR.md) | domain | The generate-security-context skill: phases and deterministic scanner. |
| [AGENTS-VALIDATOR.md](AGENTS-VALIDATOR.md) | domain | The Go validator CLI under tools/. |
| [AGENTS-GOVERNANCE.md](AGENTS-GOVERNANCE.md) | domain | Proposals, versioning, release automation, CI, and community surfaces. |

## Policy overlays

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-SECURITY-SEMANTICS.md](AGENTS-SECURITY-SEMANTICS.md) | policy | The trust model behind security declarations, spanning spec, schema, generator, and validator. |

## Validation

```bash
go run scripts/contextctl.go check  --repo .
go run scripts/contextctl.go routes --repo . --cases .subagents/route-cases.json
```
