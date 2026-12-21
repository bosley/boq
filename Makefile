GOPATH:=$(shell go env GOPATH)

.PHONY: run
run:
	go run ./cmd/boqc

.PHONY: setup
setup:
	mkdir -p build

.PHONY: clean
clean:
	rm -rf build

.PHONY: build-mac
build-mac: clean setup
	go build -o build/boqc ./cmd/boqc

.PHONY: build-linux
build-linux: clean setup
	CGO_ENABLED=0 GOOS=linux go build -o build/boqc ./cmd/boqc

.PHONY: test
test:
	go test -v -race ./...

.PHONY: cover
cover:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
