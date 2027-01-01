.DEFAULT_GOAL := build

BIN_DIR := bin
GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)

# utility
.PHONY: clean reset

clean:
	rm -rf .tmp/* replays/* traces/*

reset:
	rm -rf replays/* traces/*

# backend
.PHONY: vet test test-games lint setup-lint build

vet:
	go vet ./cmd/... ./games/... ./internal/...

test:
	go test ./cmd/... ./internal/...

test-games:
	go test ./games/...

# Runs golangci-lint with .golangci.yml
lint:
	golangci-lint run ./cmd/... ./games/... ./internal/...

# Installs golangci-lint into $(go env GOPATH)/bin, the version that CI runs
setup-lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

build:
	mkdir -p $(BIN_DIR)
	go build -ldflags="-w -s" -o $(BIN_DIR)/arena ./cmd/arena

# match runner
.PHONY: build-fall2026-agents match-fall2026
FALL2026_AGENTS := games/fall2026/agents
FALL2026_CPPBOT := $(BIN_DIR)/bot-fall2026-cpp
FALL2026_PYBOT  := $(BIN_DIR)/bot-fall2026-py

build-fall2026-agents:
	rm -f $(BIN_DIR)/bot-*
	g++ -std=c++17 -O2 -o $(FALL2026_CPPBOT) $(FALL2026_AGENTS)/bot.cpp
	cp -f $(FALL2026_AGENTS)/bot.py $(FALL2026_PYBOT)

match-fall2026:
	./$(BIN_DIR)/arena run fall2026 --blue=./$(FALL2026_CPPBOT) --red=./$(FALL2026_PYBOT) \
		--seed=468706172918629800 --simulations 50 --trace

# analytics
.PHONY: replay analyze

replay:
	./$(BIN_DIR)/arena replay fall2026 mrsombre

analyze:
	./$(BIN_DIR)/arena analyze fall2026
