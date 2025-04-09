GOPATH:=$(shell go env GOPATH)

.PHONY: run
run:
	go run main.go

setup:
	mkdir -p build

clean:
	rm -rf build

.PHONY: build-mac
build-mac: clean setup
	go build -o build/boq ./cmd/boqc/*.go

.PHONY: build-linux
build-linux: clean setup
	CGO_ENABLED=0 GOOS=linux go build -o build/boq ./cmd/boqc/*.go

.PHONY: test
test:
	go test -v -race ./... -v
