ARG APPNAME=simplek8s-bot-depupd
ARG UPX_VERSION=4.0.2

# Compile Golang program
FROM golang:1.21 AS builder
ARG APPNAME
WORKDIR /usr/src/${APPNAME}

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

# Compile static binary
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY Makefile .
RUN make

# UPX Golang program
FROM alpine AS upx
ARG APPNAME
ARG UPX_VERSION

# Fetch and run UPX static binary
RUN set -ex ;\
	apk add curl ;\
	ARCH=$(arch | sed s/aarch64/arm64/ | sed s/x86_64/amd64/) ;\
	curl -L "https://github.com/upx/upx/releases/download/v${UPX_VERSION}/upx-${UPX_VERSION}-${ARCH}_linux.tar.xz" | tar xJ -C /usr/local/bin/ --strip-components=1 "upx-${UPX_VERSION}-${ARCH}_linux/upx"
COPY --from=builder "/usr/src/${APPNAME}/build/${APPNAME}" "/usr/local/bin/${APPNAME}"
RUN upx --best --ultra-brute "/usr/local/bin/${APPNAME}"
RUN ln -s "/usr/local/bin/${APPNAME}" "/usr/local/bin/entrypoint"

# Final container
FROM gcr.io/distroless/static
ARG APPNAME
ENTRYPOINT ["/usr/local/bin/entrypoint"]
COPY --from=upx --chown=root:root \
	"/usr/local/bin/${APPNAME}" \
	"/usr/local/bin/entrypoint" \
	"/usr/local/bin/"
USER nonroot:nonroot
WORKDIR /home/nonroot
