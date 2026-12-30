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
.PHONY: build-summer2026-agents match-summer2026
SUMMER2026_AGENTS := games/summer2026/agents
SUMMER2026_CPPBOT := $(BIN_DIR)/bot-summer2026-cpp
SUMMER2026_PYBOT  := $(BIN_DIR)/bot-summer2026-py

build-summer2026-agents:
	rm -f $(BIN_DIR)/bot-*
	g++ -std=c++17 -O2 -o $(SUMMER2026_CPPBOT) $(SUMMER2026_AGENTS)/bot.cpp
	cp -f $(SUMMER2026_AGENTS)/bot.py $(SUMMER2026_PYBOT)

match-summer2026:
	./$(BIN_DIR)/arena run summer2026 --blue=./$(SUMMER2026_CPPBOT) --red=./$(SUMMER2026_PYBOT) \
		--seed=468706172918629800 --simulations 50 --trace

# analytics
.PHONY: replay analyze

replay:
	./$(BIN_DIR)/arena replay summer2026 mrsombre

analyze:
	./$(BIN_DIR)/arena analyze summer2026
