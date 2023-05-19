.DEFAULT_GOAL := build

BUILD_DIR=./build
BINARY_NAME=simplek8s-bot-depupd
VERSION:=$(shell date --utc +%s)-$(shell git describe --tags --first-parent --dirty --always)
export VERSION
LDFLAGS=-X main.Version=${VERSION} -extldflags=-static -w -s
GO_SOURCE=$(shell find -type f -name '*.go')

.PHONY: _build_mkdir_output
_build_mkdir_output:
	mkdir -p "${BUILD_DIR}"

${BUILD_DIR}/${BINARY_NAME}: _build_mkdir_output ${GO_SOURCE}
	CGO_ENABLED=0 \
		go build \
			-trimpath \
			-ldflags="${LDFLAGS}" \
			-o "$@" \
			./cmd/bot

.PHONY: build
build: ${BUILD_DIR}/${BINARY_NAME}

.PHONY: test
test:
	go test -v ./... -cover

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
cover: ${BUILD_DIR}/cover.txt ${BUILD_DIR}/cover.html

.PHONY: clean
clean:
	go clean ;\
	rm -rf "${BUILD_DIR}"

.PHONY: publish
publish:
	docker buildx build \
		-f Containerfile \
		--platform linux/amd64,linux/arm64 \
		--push \
		-t registry.example.org/simplek8s/${BINARY_NAME} \
		.
