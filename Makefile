BINARY := shmate
BIN_DIR := bin
CMD := ./cmd/shmate

.PHONY: help build run install test build-linux package-linux clean

help:
	@echo "shmate Makefile targets:"
	@echo "  make run          - Build and launch shmate locally"
	@echo "  make install      - Install from source into ~/.local/bin"
	@echo "  make build        - Build local binary ($(BIN_DIR)/$(BINARY))"
	@echo "  make build-linux  - Cross-compile Linux amd64 & arm64 binaries"
	@echo "  make package-linux - Build Linux archives with licenses and checksums"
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

build-linux:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-linux-amd64 $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-linux-arm64 $(CMD)

package-linux: build-linux
	sh scripts/package-linux.sh "$(BIN_DIR)"

clean:
	rm -rf $(BIN_DIR)
