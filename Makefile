# chaoxing-homework-skill — build / test / check
# Go relay is the network daemon; Python scripts are the course workflow.

GO ?= go
PY ?= python3

.PHONY: build test check vet compile clean

build: ## build the Go CONNECT relay (single static binary)
	cd scripts/relay-go && $(GO) build -o relay .

vet:
	cd scripts/relay-go && $(GO) vet ./...

test: ## Go unit tests (CONNECT relay behavior)
	cd scripts/relay-go && $(GO) test ./...

compile: ## byte-compile every Python script
	$(PY) -m py_compile scripts/*.py

check: vet test compile ## everything CI runs
	@echo "check OK"

clean:
	rm -f scripts/relay-go/relay
	rm -rf scripts/__pycache__
