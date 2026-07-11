SHELL := /bin/bash
.DEFAULT_GOAL := help

SCRIPTS_DIR := scripts
CTL         := go run $(SCRIPTS_DIR)/contextctl.go
EXAMPLES    := abductive-triage security-context-spec

# --- Quality ---

.PHONY: test
test: ## Run Go tests (fixtures + golden examples)
	cd $(SCRIPTS_DIR) && go test -v -count=1 ./...

.PHONY: lint
lint: ## Vet Go code and validate example JSON files
	cd $(SCRIPTS_DIR) && go vet ./...
	@for f in examples/*/source.json examples/*/inventory.json examples/*/expected/.subagents/route-cases.json; do \
		python3 -c "import json; json.load(open('$$f'))" || exit 1; \
	done; echo "JSON fixtures: valid"

.PHONY: fmt
fmt: ## Format Go code
	cd $(SCRIPTS_DIR) && gofmt -w .

.PHONY: fmt-check
fmt-check: ## Check Go formatting (CI)
	@cd $(SCRIPTS_DIR) && test -z "$$(gofmt -l .)" || (echo "Go files need formatting:"; gofmt -l .; exit 1)

.PHONY: check
check: lint fmt-check test check-examples ## Full CI: lint + fmt-check + test + golden validation

# --- Golden examples ---

.PHONY: check-examples
check-examples: ## Validate both golden context sets (check + routes)
	@for e in $(EXAMPLES); do \
		echo "=== $$e ==="; \
		$(CTL) check  --repo examples/$$e/expected --inventory examples/$$e/inventory.json || exit 1; \
		$(CTL) routes --repo examples/$$e/expected --cases examples/$$e/expected/.subagents/route-cases.json || exit 1; \
	done

.PHONY: regen-inventories
regen-inventories: ## Regenerate golden inventories from local sibling clones: make regen-inventories SIBLINGS=../
	@if [ -z "$(SIBLINGS)" ]; then echo "Usage: make regen-inventories SIBLINGS=/path/containing/clones"; exit 1; fi
	@for e in $(EXAMPLES); do \
		$(CTL) scan --repo $(SIBLINGS)/$$e > examples/$$e/inventory.json; \
		echo "regenerated examples/$$e/inventory.json"; \
	done

# --- Tool wrappers ---

.PHONY: scan
scan: ## Scan a repo: make scan REPO=/path/to/repo
	@if [ -z "$(REPO)" ]; then echo "Usage: make scan REPO=/path/to/repo"; exit 1; fi
	$(CTL) scan --repo $(REPO)

.PHONY: ctl-check
ctl-check: ## Validate a repo's context set: make ctl-check REPO=/path/to/repo
	@if [ -z "$(REPO)" ]; then echo "Usage: make ctl-check REPO=/path/to/repo"; exit 1; fi
	$(CTL) check --repo $(REPO)

.PHONY: drift
drift: ## Drift-report a repo's context set: make drift REPO=/path/to/repo
	@if [ -z "$(REPO)" ]; then echo "Usage: make drift REPO=/path/to/repo"; exit 1; fi
	$(CTL) drift --repo $(REPO)

# --- Help ---

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'
