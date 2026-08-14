VERSION ?= 0.0.0.dev
BIN_DIR = $(HOME)/.local/bin

GO_FILES = $(shell find . -type f -name "*.go")

BIN_NAME = ca1p
LINUX_OUTPUT_FILE = $(BIN_NAME)-$(VERSION)-linux-amd64
LINUX_ARM64_OUTPUT_FILE = $(BIN_NAME)-$(VERSION)-linux-arm64
MAC_OUTPUT_FILE = $(BIN_NAME)-$(VERSION)-darwin-amd64
MAC_ARM64_OUTPUT_FILE = $(BIN_NAME)-$(VERSION)-darwin-arm64
LINUX_INSTALL_FILE := $(BIN_DIR)/$(BIN_NAME)

DEPS := go.sum

LD_FLAGS = -ldflags="-s -w -X github.com/sorend/$(BIN_NAME)/cmd.version=$(VERSION)"

.PHONY: help build clean install

help:
	@echo 'Usage:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

$(DEPS): go.mod
	go get
	go mod tidy
	touch $(DEPS)

$(LINUX_OUTPUT_FILE): $(DEPS) $(GO_FILES)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $@ -buildvcs=false $(LD_FLAGS)

$(LINUX_ARM64_OUTPUT_FILE): $(DEPS) $(GO_FILES)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $@ -buildvcs=false $(LD_FLAGS)

$(MAC_OUTPUT_FILE): $(DEPS) $(GO_FILES)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o $@ -buildvcs=false $(LD_FLAGS)

$(MAC_ARM64_OUTPUT_FILE): $(DEPS) $(GO_FILES)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o $@ -buildvcs=false $(LD_FLAGS)

build: $(LINUX_OUTPUT_FILE) $(LINUX_ARM64_OUTPUT_FILE) $(MAC_OUTPUT_FILE) $(MAC_ARM64_OUTPUT_FILE) ## Build Linux and Mac binaries
	@echo Done...

clean: ## Clean build artifacts
	go clean
	rm -f $(BIN_NAME)-*-linux-amd64 $(BIN_NAME)-*-linux-arm64 $(BIN_NAME)-*-darwin-amd64 $(BIN_NAME)-*-darwin-arm64

$(LINUX_INSTALL_FILE): $(LINUX_OUTPUT_FILE)
	install $(LINUX_OUTPUT_FILE) $(BIN_DIR)/$(BIN_NAME)

install: $(LINUX_INSTALL_FILE) ## Install the Linux version locally
	@echo "Installed :-)"