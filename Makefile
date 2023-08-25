.PHONY: all proto prepare build

all: build

build: proto
	go build -o ./build/media-server ./app/main.go

proto:
	protoc \
		--proto_path=api/proto/ \
		--go_out=api/proto/ --go_opt=paths=source_relative \
		--go-grpc_out=api/proto/ --go-grpc_opt=paths=source_relative \
		api/proto/server.proto

prepare:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

start:
	daemon ./build/media-server serve --config ./build/config/server.json

stop:
	pgrep -f "media-server"| xargs kill
# to install protoc
# https://github.com/protocolbuffers/protobuf/releases 
# unpack protoc-xx.x-linux-x86_64.zip to $GOPATH

# export GRPC_GO_LOG_VERBOSITY_LEVEL=99
# export GRPC_GO_LOG_SEVERITY_LEVEL=info
