.PHONY: all build build-console build-mcp run-console test clean

all: build

build: build-console build-mcp

build-console:
	@echo "==> Compilando Jambu Core Web Console..."
	@cd jambu-console && go build -ldflags="-s -w" -o ../bin/jambu-console main.go

build-mcp:
	@echo "==> Compilando Jambu Core MCP Server..."
	@cd jambu-mcp && go build -ldflags="-s -w" -o ../bin/jambu-mcp main.go

run-console: build-console
	@echo "==> Iniciando Jambu Core Web Console em http://localhost:8090"
	@./bin/jambu-console

test:
	@echo "==> Executando testes..."
	@cd jambu-mcp && go test ./...
	@cd jambu-console && go test ./...

clean:
	@rm -rf bin/
