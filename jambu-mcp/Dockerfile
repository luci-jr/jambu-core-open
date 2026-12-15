# Multi-stage build para o Jambu Core MCP Server em Go nativo
FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /jambu-mcp ./main.go

# Runtime leve em Alpine Linux
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata docker-cli procps

COPY --from=builder /jambu-mcp /usr/local/bin/jambu-mcp
RUN chmod +x /usr/local/bin/jambu-mcp

ENV MCP_TRANSPORT=sse \
    MCP_PORT=8085 \
    JAMBU_CORE=/jambu-core

EXPOSE 8085

ENTRYPOINT ["/usr/local/bin/jambu-mcp"]
