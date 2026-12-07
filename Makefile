.PHONY: all proto prepare build

all: build

build: proto
	go build -o ./build/media-server ./app/main.go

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
