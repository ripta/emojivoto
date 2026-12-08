.PHONY: package protoc test

target_dir := target

clean:
	rm -rf gen
	rm -rf $(target_dir)
	mkdir -p $(target_dir)
	mkdir -p gen

PROTOC ?= ../bin/protoc

# The CPU architecture to compile for. Docker sets TARGETARCH in a
# multi-platform build. Tests always run on the host's architecture.
TARGETARCH ?= $(shell go env GOARCH)

protoc:
	$(PROTOC) -I .. ../proto/*.proto --go_out=paths=source_relative:./gen --go-grpc_out=paths=source_relative:./gen

package: protoc compile

compile:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(TARGETARCH) go build -v -o $(target_dir)/$(svc_name) cmd/server.go

test:
	go test ./...

run:
	go run cmd/server.go
