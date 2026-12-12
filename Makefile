BINARY := smate
BIN_DIR := bin
CMD := ./cmd/smate

.PHONY: help build run test build-linux clean

help:
	@echo "SMate Makefile targets:"
	@echo "  make run          - Build and launch SMate locally"
	@echo "  make build        - Build local binary ($(BIN_DIR)/$(BINARY))"
	@echo "  make build-linux  - Cross-compile Linux amd64 & arm64 binaries"
	@echo "  make test         - Run Go unit tests"
	@echo "  make clean        - Remove build artifacts"

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) $(CMD)

run: build
	./$(BIN_DIR)/$(BINARY)

test:
	go test -v ./...

build-linux:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-linux-amd64 $(CMD)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o $(BIN_DIR)/$(BINARY)-linux-arm64 $(CMD)

clean:
	rm -rf $(BIN_DIR)
