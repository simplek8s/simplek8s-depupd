ARG APPNAME=simplek8s-bot-depupd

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
COPY .git ./.git
RUN make

# UPX Golang program
FROM alpine AS upx
ARG APPNAME

# Fetch and run UPX static binary
RUN apk add --no-cache upx
COPY --from=builder "/usr/src/${APPNAME}/build/${APPNAME}" "/usr/local/bin/${APPNAME}"
# The reason to create here the symlink is because gcr.io/distroless does not have the cmd ln
RUN upx --best -o "/usr/local/bin/entrypoint" "/usr/local/bin/${APPNAME}"

# Final container
FROM gcr.io/distroless/static
ARG APPNAME

ENTRYPOINT ["/usr/local/bin/entrypoint"]
COPY --from=upx --chown=root:root \
	"/usr/local/bin/entrypoint" \
	"/usr/local/bin/"
USER nonroot:nonroot
WORKDIR /home/nonroot
