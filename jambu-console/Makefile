.PHONY: build run test deb docker-build clean

VERSION ?= 3.3.0

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.ConsoleVersion=$(VERSION)" -o bin/jambu-console main.go

run: build
	./bin/jambu-console

test:
	go test ./...

deb: build
	./lancador/linux/build-deb.sh $(VERSION) amd64

docker-build:
	docker build -t jambu-console:$(VERSION) .

clean:
	rm -f bin/jambu-console
