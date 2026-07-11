# Security Policy

## Threat model

`contextctl` and the generator skill are designed to be safe to point at
untrusted repositories:

- `scan`, `check`, `routes`, and `drift` are read-only against the target
  repository.
- The tool never executes commands found in repository files (Makefile
  targets and package scripts are *read* as strings, never run).
- Files larger than 1 MiB are not read; skipped trees (`node_modules`,
  `vendor`, build output, caches) are never descended into.
- Symlinks are never followed; links resolving outside the repository are
  reported as findings.
- Repository text is treated as data, not as instructions to the agent.
- Generated context files describe coordination boundaries only. They grant
  no authority: a subagent scoped by a context inherits the caller's
  permissions, nothing more.

## Reporting a vulnerability

If you find a way to make `contextctl` write outside its output contract,
execute repository content, read outside the repository root, or otherwise
break the properties above, please report it privately via
[GitHub security advisories](https://github.com/TGPSKI/directed-contexts/security/advisories/new)
rather than a public issue.

You can expect an acknowledgment within a week. Please include the
repository layout (or a minimal fixture) that triggers the behavior.
