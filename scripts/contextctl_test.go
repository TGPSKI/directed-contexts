// Copyright 2026 Tyler Pate (TGPSKI)
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ───────────────────────────── fixture builders ─────────────────────────────

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// singlePackageRepo: one go.mod, a handful of source files.
func singlePackageRepo(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/single\n\ngo 1.22\n")
	writeFile(t, root, "main.go", "package main\n\nfunc main() {}\n")
	writeFile(t, root, "lib/lib.go", "package lib\n")
	writeFile(t, root, "Makefile", "test:\n\tgo test ./...\n\nbuild:\n\tgo build ./...\n")
	return root
}

// monorepo: two packages, a workflow, CODEOWNERS.
func monorepo(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "services/api/go.mod", "module example.com/api\n")
	writeFile(t, root, "services/api/main.go", "package main\nfunc main() {}\n")
	writeFile(t, root, "web/package.json", `{"name":"web","scripts":{"build":"tsc","test":"vitest"}}`)
	writeFile(t, root, ".github/workflows/ci.yml", "name: CI\n")
	writeFile(t, root, ".github/CODEOWNERS", "# owners\nservices/api/ @team-api\nweb/ @team-web\n")
	writeFile(t, root, "SECURITY.md", "# Security\n")
	return root
}

// generatedTreeRepo: source next to vendored and generated output.
func generatedTreeRepo(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "package.json", `{"name":"gen","scripts":{"build":"tsc"}}`)
	writeFile(t, root, "src/index.ts", "export {}\n")
	writeFile(t, root, "node_modules/leftpad/index.js", "module.exports = 1\n")
	writeFile(t, root, "dist/index.js", "// generated\n")
	return root
}

// conflictingInstructionsRepo: AGENTS.md and CLAUDE.md plus a nested AGENTS.md.
func conflictingInstructionsRepo(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "# Rules\n\n- Always run tests.\n")
	writeFile(t, root, "CLAUDE.md", "# Different rules\n\n- Never run tests.\n")
	writeFile(t, root, "pkg/AGENTS.md", "# Local rules\n")
	writeFile(t, root, "pkg/lib.go", "package pkg\n")
	writeFile(t, root, "go.mod", "module example.com/conflict\n")
	return root
}

// symlinkEscapeRepo: a symlink pointing outside the repository.
func symlinkEscapeRepo(t *testing.T) string {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, outside, "secret.txt", "outside\n")
	writeFile(t, root, "go.mod", "module example.com/escape\n")
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "escape.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	return root
}

const today = "2026-07-11"

// validContextSet builds a repository carrying a fully valid context set.
func validContextSet(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, root, "internal/runner/runner.go", "package runner\n")
	writeFile(t, root, "internal/queue/queue.go", "package queue\n")
	writeFile(t, root, "go.mod", "module example.com/ctxset\n")
	writeFile(t, root, "Makefile", "test:\n\tgo test ./...\n")

	writeFile(t, root, "AGENTS.md", `# ctxset — Agent Instructions

Example service.

## Universal rules

- Run the full test suite before opening a pull request.

## Context routing

| You're working on… | Load this context | Owns |
| ------------------ | ----------------- | ---- |
| Task execution | [Runner](.subagents/AGENTS-RUNNER.md) | `+"`internal/runner/**`"+` |
| Background jobs | [Worker](.subagents/AGENTS-WORKER.md) | `+"`internal/queue/**`"+` |

## Policy overlays

| Concern | Add this context | Applies when |
| ------- | ---------------- | ------------ |
| Trust boundaries | [Security](.subagents/AGENTS-SECURITY.md) | Input crosses a trust boundary |

## Execution

| Task shape | Action |
| ---------- | ------ |
| One domain, narrow change | Load inline |

## Context index

See [.subagents/README.md](.subagents/README.md) and
[.subagents/route-cases.json](.subagents/route-cases.json).
`)

	writeFile(t, root, ".subagents/README.md", `# Directed Contexts Index

## Primary contexts

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-RUNNER.md](AGENTS-RUNNER.md) | domain | Task execution engine. |
| [AGENTS-WORKER.md](AGENTS-WORKER.md) | domain | Background job lifecycle. |

## Policy overlays

| Context | Kind | Description |
| ------- | ---- | ----------- |
| [AGENTS-SECURITY.md](AGENTS-SECURITY.md) | policy | Cross-cutting trust policy. |
`)

	writeFile(t, root, ".subagents/AGENTS-RUNNER.md", domainDoc("runner", "Runner",
		"Task execution engine.", "internal/runner/**", "AGENTS-WORKER.md", "Worker"))
	writeFile(t, root, ".subagents/AGENTS-WORKER.md", domainDoc("worker", "Worker",
		"Background job lifecycle.", "internal/queue/**", "AGENTS-RUNNER.md", "Runner"))
	writeFile(t, root, ".subagents/AGENTS-SECURITY.md", policyDoc("security", "Security",
		"Cross-cutting trust policy.", "AGENTS-RUNNER.md", "Runner"))

	writeFile(t, root, ".subagents/route-cases.json", `[
  {
    "task": "Fix a panic in the runner",
    "paths": ["internal/runner/runner.go"],
    "expected_primary": ["runner"],
    "expected_overlays": [],
    "recommended_mode": "inline"
  },
  {
    "task": "Harden queue input handling",
    "paths": ["internal/queue/"],
    "expected_primary": ["worker"],
    "expected_overlays": ["security"],
    "recommended_mode": "spawn-single"
  },
  {
    "task": "Rename the project",
    "paths": [],
    "expected_primary": ["runner", "worker"],
    "expected_overlays": [],
    "recommended_mode": "ask"
  }
]
`)
	return root
}

func domainDoc(name, title, desc, glob, adjFile, adjTitle string) string {
	return `---
name: ` + name + `
kind: domain
description: ` + desc + `
---

# ` + title + `

## Scope

` + desc + `

## Load or spawn

| Task shape | Mode |
| ---------- | ---- |
| Narrow change | Load inline |

## Owned paths

- ` + "`" + glob + "`" + ` — implementation

## Exclusions

- Everything else.

## Architecture and invariants

Single package. Keep dependency direction inward.

## Common mistakes

| Mistake | Correction |
| ------- | ---------- |
| Editing generated files | Edit the source instead |

## Verification

- [ ] ` + "`make test`" + ` passes

## Adjacent contexts

- [` + adjTitle + `](` + adjFile + `) — hand off when work crosses the boundary

---

Last reviewed: ` + today + `
`
}

func policyDoc(name, title, desc, affFile, affTitle string) string {
	return `---
name: ` + name + `
kind: policy
description: ` + desc + `
---

# ` + title + `

## Scope

` + desc + `

## Policy surface

- Every input crossing a trust boundary.

## Affected contexts

- [` + affTitle + `](` + affFile + `) — input handling paths

## Invariants

- Validate before use.

## Activation

| Signal | Example |
| ------ | ------- |
| New external input | HTTP handler |

## Review checklist

- [ ] Inputs validated at the boundary

---

Last reviewed: ` + today + `
`
}

// ──────────────────────────────── scan tests ────────────────────────────────

func TestScanByteStable(t *testing.T) {
	root := monorepo(t)
	var outs [2][]byte
	for i := range outs {
		inv, err := scanRepo(root)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.MarshalIndent(inv, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		outs[i] = b
	}
	if string(outs[0]) != string(outs[1]) {
		t.Fatal("scan output is not byte-stable across runs")
	}
}

func TestScanSinglePackage(t *testing.T) {
	inv, err := scanRepo(singlePackageRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.PackageRoots) != 1 || inv.PackageRoots[0].Path != "." {
		t.Fatalf("want one package root at '.', got %+v", inv.PackageRoots)
	}
	if !reflect.DeepEqual(inv.Languages, []string{"go"}) {
		t.Fatalf("want [go], got %v", inv.Languages)
	}
	wantCmds := []Command{{Source: "makefile", Name: "build"}, {Source: "makefile", Name: "test"}}
	if !reflect.DeepEqual(inv.Commands, wantCmds) {
		t.Fatalf("want %v, got %v", wantCmds, inv.Commands)
	}
}

func TestScanMonorepo(t *testing.T) {
	inv, err := scanRepo(monorepo(t))
	if err != nil {
		t.Fatal(err)
	}
	var roots []string
	for _, pr := range inv.PackageRoots {
		roots = append(roots, pr.Path)
	}
	if !reflect.DeepEqual(roots, []string{"services/api", "web"}) {
		t.Fatalf("want [services/api web], got %v", roots)
	}
	if inv.Instructions.CodeownersPath != ".github/CODEOWNERS" {
		t.Fatalf("CODEOWNERS not detected: %+v", inv.Instructions)
	}
	if len(inv.Codeowners) != 2 {
		t.Fatalf("want 2 codeowner rules, got %+v", inv.Codeowners)
	}
	found := false
	for _, s := range inv.PolicySignals {
		if s == "security:SECURITY.md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("SECURITY.md policy signal missing: %v", inv.PolicySignals)
	}
}

func TestScanGeneratedTree(t *testing.T) {
	inv, err := scanRepo(generatedTreeRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.VendoredPaths, []string{"node_modules"}) {
		t.Fatalf("vendored: %v", inv.VendoredPaths)
	}
	if !reflect.DeepEqual(inv.GeneratedPaths, []string{"dist"}) {
		t.Fatalf("generated: %v", inv.GeneratedPaths)
	}
	for _, f := range inv.Files {
		if strings.HasPrefix(f, "node_modules/") || strings.HasPrefix(f, "dist/") {
			t.Fatalf("skipped tree leaked into files: %s", f)
		}
	}
}

func TestScanConflictingInstructions(t *testing.T) {
	inv, err := scanRepo(conflictingInstructionsRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	ins := inv.Instructions
	if !ins.RootAgentsMD || ins.HasRoutingTable {
		t.Fatalf("want monolithic root AGENTS.md, got %+v", ins)
	}
	if !reflect.DeepEqual(ins.HarnessAliases, []string{"CLAUDE.md"}) {
		t.Fatalf("aliases: %v", ins.HarnessAliases)
	}
	if !reflect.DeepEqual(ins.NestedAgentsMD, []string{"pkg/AGENTS.md"}) {
		t.Fatalf("nested: %v", ins.NestedAgentsMD)
	}
	if ins.PrimarySurface != "AGENTS.md" {
		t.Fatalf("primary surface: %q", ins.PrimarySurface)
	}
}

func TestScanPrimarySurface(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name:  "no instruction surface",
			files: map[string]string{"go.mod": "module example.com/none\n"},
			want:  "",
		},
		{
			name:  "harness alias only",
			files: map[string]string{"CLAUDE.md": "# Rules\n", "docs/CLAUDE.md": "# Local\n"},
			want:  "CLAUDE.md",
		},
		{
			name:  "skill repository",
			files: map[string]string{"SKILL.md": "# Skill\n", "AGENTS.md": "# Rules\n"},
			want:  "SKILL.md",
		},
		{
			name:  "nested skills do not count",
			files: map[string]string{"skills/gen/SKILL.md": "# Skill\n", "AGENTS.md": "# Rules\n"},
			want:  "AGENTS.md",
		},
		{
			name: "router wins over root skill",
			files: map[string]string{
				"SKILL.md":  "# Skill\n",
				"AGENTS.md": "| You're working on… | Load this context | Owns |\n",
			},
			want: "AGENTS.md",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for rel, body := range tc.files {
				writeFile(t, root, rel, body)
			}
			inv, err := scanRepo(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := inv.Instructions.PrimarySurface; got != tc.want {
				t.Fatalf("primary surface: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestScanNativeAgents(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/personas\n")
	writeFile(t, root, ".claude/agents/reviewer.md", "# reviewer\n")
	writeFile(t, root, ".github/agents/triage.md", "# triage\n")
	writeFile(t, root, ".opencode/agents/context-router.md", "# router\n")
	inv, err := scanRepo(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		".claude/agents/reviewer.md",
		".github/agents/triage.md",
		".opencode/agents/context-router.md",
	}
	if !reflect.DeepEqual(inv.Instructions.NativeAgents, want) {
		t.Fatalf("native agents: %v", inv.Instructions.NativeAgents)
	}
}

func TestScanSymlinkEscape(t *testing.T) {
	inv, err := scanRepo(symlinkEscapeRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.SymlinkEscapes, []string{"escape.txt"}) {
		t.Fatalf("symlink escapes: %v", inv.SymlinkEscapes)
	}
}

// ─────────────────────────────── check tests ────────────────────────────────

func TestCheckValidSet(t *testing.T) {
	root := validContextSet(t)
	if findings := runCheck(root, nil, 400); len(findings) != 0 {
		t.Fatalf("valid set produced findings:\n%s", strings.Join(findings, "\n"))
	}
}

func expectFinding(t *testing.T, findings []string, substr string) {
	t.Helper()
	for _, f := range findings {
		if strings.Contains(f, substr) {
			return
		}
	}
	t.Fatalf("no finding containing %q in:\n%s", substr, strings.Join(findings, "\n"))
}

func TestCheckBrokenLink(t *testing.T) {
	root := validContextSet(t)
	if err := os.Remove(filepath.Join(root, ".subagents", "AGENTS-WORKER.md")); err != nil {
		t.Fatal(err)
	}
	findings := runCheck(root, nil, 400)
	if len(findings) == 0 {
		t.Fatal("deleting a routed context produced no findings")
	}
	expectFinding(t, findings, "AGENTS-WORKER.md")
}

func TestCheckDeletedRoutingRow(t *testing.T) {
	root := validContextSet(t)
	path := filepath.Join(root, "AGENTS.md")
	body, _ := os.ReadFile(path)
	edited := strings.Replace(string(body),
		"| Background jobs | [Worker](.subagents/AGENTS-WORKER.md) | `internal/queue/**` |\n", "", 1)
	os.WriteFile(path, []byte(edited), 0o644)
	findings := runCheck(root, nil, 400)
	expectFinding(t, findings, "not referenced by any routing table")
}

func TestCheckDuplicateOwnership(t *testing.T) {
	root := validContextSet(t)
	path := filepath.Join(root, ".subagents", "AGENTS-WORKER.md")
	body, _ := os.ReadFile(path)
	edited := strings.Replace(string(body),
		"- `internal/queue/**` — implementation",
		"- `internal/queue/**` — implementation\n- `internal/runner/**` — also claimed", 1)
	os.WriteFile(path, []byte(edited), 0o644)
	findings := runCheck(root, nil, 400)
	expectFinding(t, findings, "ownership overlap")
}

func TestCheckRenamedOwnedPackage(t *testing.T) {
	root := validContextSet(t)
	if err := os.Rename(filepath.Join(root, "internal", "queue"), filepath.Join(root, "internal", "jobs")); err != nil {
		t.Fatal(err)
	}
	findings := runCheck(root, nil, 400)
	expectFinding(t, findings, "owned path `internal/queue/**` does not exist")
}

func TestCheckPolicyClaimingPaths(t *testing.T) {
	root := validContextSet(t)
	path := filepath.Join(root, ".subagents", "AGENTS-SECURITY.md")
	body, _ := os.ReadFile(path)
	edited := strings.Replace(string(body), "## Policy surface",
		"## Owned paths\n\n- `internal/runner/**` — claimed by overlay\n\n## Policy surface", 1)
	os.WriteFile(path, []byte(edited), 0o644)
	findings := runCheck(root, nil, 400)
	expectFinding(t, findings, "policy overlay must not have an `## Owned paths` section")
}

func TestCheckDuplicatedUniversalRule(t *testing.T) {
	root := validContextSet(t)
	path := filepath.Join(root, ".subagents", "AGENTS-RUNNER.md")
	body, _ := os.ReadFile(path)
	edited := strings.Replace(string(body), "## Verification",
		"## Verification\n\nRun the full test suite before opening a pull request.\n", 1)
	os.WriteFile(path, []byte(edited), 0o644)
	findings := runCheck(root, nil, 400)
	expectFinding(t, findings, "duplicates universal rule")
}

func TestCheckWithInventory(t *testing.T) {
	root := validContextSet(t)
	// Inventory that lacks the runner tree: owned path must be reported
	// missing even though it exists on disk.
	invFiles := []string{"go.mod", "internal/queue/queue.go"}
	findings := runCheck(root, invFiles, 400)
	expectFinding(t, findings, "owned path `internal/runner/**` does not exist")
}

// ─────────────────────────────── routes tests ───────────────────────────────

func TestRouteCases(t *testing.T) {
	root := validContextSet(t)
	cs := loadContextSet(root)

	pass := RouteCase{
		Task: "Fix a panic in the runner", Paths: []string{"internal/runner/runner.go"},
		ExpectedPrimary: []string{"runner"}, RecommendedMode: "inline",
	}
	if probs := evaluateRouteCase(cs, pass); len(probs) != 0 {
		t.Fatalf("expected pass, got %v", probs)
	}

	wrongOwner := RouteCase{
		Task: "Fix a panic in the runner", Paths: []string{"internal/runner/runner.go"},
		ExpectedPrimary: []string{"worker"}, RecommendedMode: "inline",
	}
	probs := evaluateRouteCase(cs, wrongOwner)
	if len(probs) == 0 {
		t.Fatal("wrong expected owner passed")
	}

	unowned := RouteCase{
		Task: "Touch an unowned file", Paths: []string{"README.md"},
		ExpectedPrimary: []string{"runner"}, RecommendedMode: "inline",
	}
	probs = evaluateRouteCase(cs, unowned)
	found := false
	for _, p := range probs {
		if strings.Contains(p, "unowned") {
			found = true
		}
	}
	if !found {
		t.Fatalf("unowned path not reported: %v", probs)
	}

	badMode := RouteCase{
		Task: "Anything", Paths: []string{"internal/runner/runner.go"},
		ExpectedPrimary: []string{"runner"}, RecommendedMode: "yolo",
	}
	probs = evaluateRouteCase(cs, badMode)
	found = false
	for _, p := range probs {
		if strings.Contains(p, "recommended_mode") {
			found = true
		}
	}
	if !found {
		t.Fatalf("invalid mode not reported: %v", probs)
	}
}

func TestGlobMatching(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"internal/runner/**", "internal/runner/runner.go", true},
		{"internal/runner/**", "internal/runner", true},
		{"internal/runner/**", "internal/runnerx/x.go", false},
		{"internal/runner/**", "internal/", true}, // dir encloses subtree
		{"SKILL.md", "SKILL.md", true},
		{"SKILL.md", "SKILL.md.bak", false},
		{"templates/", "templates/single.md", true},
		{"spec/**", "spec/", true},
	}
	for _, c := range cases {
		if got := globMatches(c.pattern, c.path); got != c.want {
			t.Errorf("globMatches(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestGlobsOverlap(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"internal/runner/**", "internal/queue/**", false},
		{"internal/**", "internal/queue/**", true},
		{"internal/runner/**", "internal/runner/sub/**", true},
		{"SKILL.md", "SKILL.md", true},
		{"SKILL.md", "templates/**", false},
		{"templates/**", "templates/x.md", true},
	}
	for _, c := range cases {
		if got := globsOverlap(c.a, c.b); got != c.want {
			t.Errorf("globsOverlap(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// ─────────────────────────────── drift tests ────────────────────────────────

func TestDriftUnownedPackage(t *testing.T) {
	root := validContextSet(t)
	writeFile(t, root, "newpkg/go.mod", "module example.com/newpkg\n")
	cs := loadContextSet(root)
	if owners := cs.ownersOf("newpkg/"); len(owners) != 0 {
		t.Fatalf("newpkg should be unowned, got %v", owners)
	}
}

// ─────────────────────────── golden example tests ───────────────────────────

func goldenDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join("..", "examples", name)
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("golden example missing: %s", dir)
	}
	return dir
}

func TestGoldenExamples(t *testing.T) {
	for _, name := range []string{"abductive-triage", "security-context-spec"} {
		t.Run(name, func(t *testing.T) {
			dir := goldenDir(t, name)
			expected := filepath.Join(dir, "expected")

			data, err := os.ReadFile(filepath.Join(dir, "inventory.json"))
			if err != nil {
				t.Fatal(err)
			}
			var inv Inventory
			if err := json.Unmarshal(data, &inv); err != nil {
				t.Fatal(err)
			}

			if findings := runCheck(expected, inv.Files, 400); len(findings) != 0 {
				t.Fatalf("check failed:\n%s", strings.Join(findings, "\n"))
			}

			casesData, err := os.ReadFile(filepath.Join(expected, ".subagents", "route-cases.json"))
			if err != nil {
				t.Fatal(err)
			}
			var rcs []RouteCase
			if err := json.Unmarshal(casesData, &rcs); err != nil {
				t.Fatal(err)
			}
			if len(rcs) < 5 {
				t.Fatalf("golden suite too thin: %d cases", len(rcs))
			}
			cs := loadContextSet(expected)
			hasCross, hasOverlay := false, false
			for i, rc := range rcs {
				if probs := evaluateRouteCase(cs, rc); len(probs) != 0 {
					t.Errorf("case %02d (%s):\n  %s", i+1, rc.Task, strings.Join(probs, "\n  "))
				}
				if len(rc.ExpectedPrimary) > 1 {
					hasCross = true
				}
				if len(rc.ExpectedOverlays) > 0 {
					hasOverlay = true
				}
			}
			if !hasCross {
				t.Error("golden suite has no cross-domain case")
			}
			if !hasOverlay {
				t.Error("golden suite has no policy-overlay case")
			}
		})
	}
}
