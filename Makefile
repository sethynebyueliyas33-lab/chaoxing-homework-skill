# chaoxing-homework-skill — build / test / check
# Go components are the network/utility daemons; Python scripts are the course workflow.

GO ?= go
PY ?= python3
GO_DIRS := scripts/relay-go scripts/healthcheck-go scripts/urltools-go scripts/htmlfields-go scripts/courselinks-go scripts/answers-go

.PHONY: build test check vet compile shell clean

build: ## build all Go components (single static binaries)
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) build -o $$(basename $$d | sed 's/-go$$//') .); done

vet:
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) vet ./...); done

test: ## Go unit tests (all components)
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) test ./...); done

compile: ## byte-compile every Python script
	$(PY) -m py_compile scripts/*.py

shell: ## syntax-check the installer (CI also smoke-runs it into a temp dest)
	bash -n install.sh

check: vet test compile shell ## local gate (CI additionally smoke-runs install.sh + secret scan)
	@echo "check OK"

clean:
	rm -f scripts/relay-go/relay scripts/healthcheck-go/healthcheck scripts/urltools-go/urltools scripts/htmlfields-go/htmlfields scripts/courselinks-go/courselinks scripts/answers-go/answers
	rm -rf scripts/__pycache__
