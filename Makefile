# chaoxing-homework-skill — build / test / check
# Go components are the network/utility daemons; Python scripts are the course workflow.

GO ?= go
PY ?= python3
GO_DIRS := scripts/relay-go scripts/healthcheck-go scripts/urltools-go scripts/htmlfields-go scripts/courselinks-go scripts/answers-go

.PHONY: build test check vet compile clean

build: ## build all Go components (single static binaries)
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) build -o $$(basename $$d | sed 's/-go$$//') .); done

vet:
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) vet ./...); done

test: ## Go unit tests (all components)
	@for d in $(GO_DIRS); do echo "== $$d"; (cd $$d && $(GO) test ./...); done

compile: ## byte-compile every Python script
	$(PY) -m py_compile scripts/*.py

check: vet test compile ## everything CI runs
	@echo "check OK"

clean:
	rm -f scripts/relay-go/relay scripts/healthcheck-go/healthcheck scripts/urltools-go/urltools scripts/htmlfields-go/htmlfields scripts/courselinks-go/courselinks scripts/answers-go/answers
	rm -rf scripts/__pycache__
