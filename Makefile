.PHONY: all proto prepare build

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)
LDFLAGS := -X gitlab.com/bvgm/media-server/internal/version.Version=$(VERSION) \
	-X gitlab.com/bvgm/media-server/internal/version.Commit=$(COMMIT) \
	-X gitlab.com/bvgm/media-server/internal/version.BuildDate=$(BUILD_DATE)

all: build

build: proto
	go build -ldflags "$(LDFLAGS)" -o ./build/media-server ./app/main.go

proto:
	cd api/proto && buf generate

prepare:
	go install github.com/bufbuild/buf/cmd/buf@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

start:
	daemon ./build/media-server serve --config ./build/config/server.json

stop:
	pgrep -f "media-server"| xargs kill
# to install protoc
# https://github.com/protocolbuffers/protobuf/releases 
# unpack protoc-xx.x-linux-x86_64.zip to $GOPATH

# export GRPC_GO_LOG_VERBOSITY_LEVEL=99
# export GRPC_GO_LOG_SEVERITY_LEVEL=info
