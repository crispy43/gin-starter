TAGS ?= nomsgpack

.PHONY: run dev build test race vet fmt tidy check

run:
	go run -tags=$(TAGS) .

dev:
	GIN_MODE=debug go run -tags=$(TAGS) .

build:
	mkdir -p bin
	go build -tags=$(TAGS) -trimpath -o bin/server .

test:
	go test -tags=$(TAGS) ./...

race:
	go test -race -tags=$(TAGS) ./...

vet:
	go vet -tags=$(TAGS) ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: vet test
	go mod tidy -diff
