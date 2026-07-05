.PHONY: all proto-gen build lint format test tidy

all: proto-gen build

proto-gen:
	@echo "Generating Protobuf files via buf..."
	buf generate

build:
	@echo "Building CCE CLI and Go parser plugin..."
	go build -o bin/cce ./services/cli
	go build -o bin/go-parser ./plugins/go-parser

tidy:
	@echo "Running go mod tidy across modules..."
	cd shared && go mod tidy
	cd core && go mod tidy
	cd services/cli && go mod tidy
	cd plugins/go-parser && go mod tidy

lint:
	@echo "Running golangci-lint on modules..."
	cd shared && golangci-lint run ./...
	cd core && golangci-lint run ./...
	cd services/cli && golangci-lint run ./...
	cd plugins/go-parser && golangci-lint run ./...

format:
	@echo "Formatting Go files..."
	go fmt ./shared/... ./core/... ./services/cli/... ./plugins/go-parser/...

test:
	@echo "Running unit tests across workspace modules..."
	go test -v ./shared/... ./core/... ./services/cli/... ./plugins/go-parser/...
