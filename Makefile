GOPATH:=$(shell go env GOPATH)

.PHONY: run
run:
	go run ./cmd/boqc/*.go

.PHONY: build-mac
build-mac:
	go build -o boq ./cmd/boqc/*.go

.PHONY: build-linux
build-linux:
	CGO_ENABLED=0 GOOS=linux go build -o boq

.PHONY: test
test:
	go test -v -race ./... -v
