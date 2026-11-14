.DEFAULT_GOAL := build

BUILD_DIR=./build
BINARY_NAME=simplek8s-depupd
REGISTRY ?= localhost/simplek8s
VERSION:=$(shell date --utc +%s)-$(shell git describe --tags --first-parent --dirty --always)
export VERSION
LDFLAGS=-X main.Version=${VERSION} -extldflags=-static -w -s
GO_SOURCE=$(shell find -type f -name '*.go')

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

## Tool Binaries
GOCYCLO ?= $(LOCALBIN)/gocyclo
MISSPELL ?= $(LOCALBIN)/misspell

## Tool Versions
GOCYCLO_VERSION ?= latest
MISSPELL_VERSION ?= latest


##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk command is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)


##@ Build

.PHONY: _build_mkdir_output
_build_mkdir_output:
	mkdir -p "${BUILD_DIR}"

${BUILD_DIR}/cover.out: _build_mkdir_output
	go test \
		-covermode=count \
		-coverprofile ${BUILD_DIR}/cover.out \
		$(shell go list ./... | grep -v /vendor/ | tr '\n' ' ')

${BUILD_DIR}/cover.txt: ${BUILD_DIR}/cover.out
	go tool cover -func="${BUILD_DIR}/cover.out" -o "${BUILD_DIR}/cover.txt"

${BUILD_DIR}/cover.html: ${BUILD_DIR}/cover.out
	go tool cover -html="${BUILD_DIR}/cover.out" -o "${BUILD_DIR}/cover.html"

.PHONY: cover
cover: ${BUILD_DIR}/cover.txt ${BUILD_DIR}/cover.html ## Generate coverture reports.

${BUILD_DIR}/${BINARY_NAME}: _build_mkdir_output ${GO_SOURCE}
	CGO_ENABLED=0 \
		go build \
			-trimpath \
			-ldflags="${LDFLAGS}" \
			-o "$@" \
			./cmd/simplek8s-depupd

.PHONY: build
build: ${BUILD_DIR}/${BINARY_NAME} ## Build project binary.

.PHONY: all
all: | clean test build ## Execute all tipical targets before publish.


##@ Test Dependencies

.PHONY: gocyclo
gocyclo: $(GOCYCLO) ## Download gocyclo locally if necessary.
$(GOCYCLO): $(LOCALBIN)
	test -s $(LOCALBIN)/gocyclo || GOBIN=$(LOCALBIN) go install github.com/fzipp/gocyclo/cmd/gocyclo@$(GOCYCLO_VERSION)

.PHONY: misspell
misspell: $(MISSPELL) ## Download misspell locally if necessary.
$(MISSPELL): $(LOCALBIN)
	test -s $(LOCALBIN)/misspell || GOBIN=$(LOCALBIN) go install github.com/client9/misspell/cmd/misspell@$(MISSPELL_VERSION)


##@ Test

.PHONY: cyclo
test-cyclo: gocyclo ## Run gocyclo against code.
	$(GOCYCLO) -over 15 .

.PHONY: test-misspell
test-misspell: misspell ## Run misspell against code.
	$(MISSPELL) -error cmd internal pkg LICENSE Makefile README.md

.PHONY: test-go
test-go: ## Test code.
	go test ./... -cover

.PHONY: test
test: test-cyclo test-misspell test-go ## Execute all tests.


##@ Cleaning targets

.PHONY: clean
clean: ## Remove build directory.
	go clean ;\
	rm -rf "${BUILD_DIR}"

.PHONY: mrproper
mrproper: clean ## Remove all generated files.
	rm -rf "${LOCALBIN}"


##@ Release

.PHONY: publish
publish: ## Publish container image.
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		--push \
		-t ${REGISTRY}/${BINARY_NAME} \
		.
