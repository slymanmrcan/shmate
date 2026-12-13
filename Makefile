BINARY := shmate
BIN_DIR := bin
CMD := ./cmd/shmate

.PHONY: help build run install test build-linux build-darwin package-linux package clean

help:
	@echo "shmate Makefile targets:"
	@echo "  make run          - Build and launch shmate locally"
	@echo "  make install      - Install from source into ~/.local/bin"
	@echo "  make build        - Build local binary ($(BIN_DIR)/$(BINARY))"
	@echo "  make build-linux  - Cross-compile Linux amd64 & arm64 binaries"
	@echo "  make package-linux - Build Linux archives with licenses and checksums"
	@echo "  make package      - Package Linux and macOS for amd64 and arm64"
	@echo "  make test         - Run Go unit tests"
	@echo "  make clean        - Remove build artifacts"

build:
	@mkdir -p $(BIN_DIR)
	go build -trimpath -o $(BIN_DIR)/$(BINARY) $(CMD)

run: build
	./$(BIN_DIR)/$(BINARY)

install:
	sh ./install.sh

test:
	go test -v ./...

build-linux build-darwin:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=$(@:build-%=%) GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-$(@:build-%=%)-amd64 $(CMD)
	CGO_ENABLED=0 GOOS=$(@:build-%=%) GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-$(@:build-%=%)-arm64 $(CMD)

package-linux: build-linux
	sh scripts/package.sh "$(BIN_DIR)" linux

package: build-linux build-darwin
	sh scripts/package.sh "$(BIN_DIR)" linux darwin

clean:
	rm -rf $(BIN_DIR)
