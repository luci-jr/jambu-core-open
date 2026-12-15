# Multi-stage build do Jambu Core Web Console (Go)
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ cmd/
COPY internal/ internal/
COPY web/ web/
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o jambu-console main.go

# Imagem de produção: só o necessário para o console e o terminal web.
FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive
ENV TZ=America/Belem

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    bash \
    curl \
    jq \
    git \
    procps \
    nano \
    openssh-client \
    && rm -rf /var/lib/apt/lists/*

RUN git config --global --add safe.directory /jambu-core && \
    echo 'export PS1="\[\e[1;32m\]jambu-core\[\e[0m\]:\[\e[1;34m\]\w\[\e[0m\]# "' >> /etc/bash.bashrc && \
    echo "alias ll='ls -la --color=auto'" >> /etc/bash.bashrc

WORKDIR /app

COPY --from=builder /app/jambu-console /usr/local/bin/jambu-console

ENV CONSOLE_PORT=8090
ENV JAMBU_DIR=/jambu-core
ENV HOSTNAME=jambu-console
ENV HOME=/root

EXPOSE 8090

ENTRYPOINT ["/usr/local/bin/jambu-console"]
