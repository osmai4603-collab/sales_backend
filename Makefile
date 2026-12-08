.PHONY: build test vet tidy

build:
	go build ./cmd/...

test:
	go test -race ./tests/architecture/...

vet:
	go vet ./...

tidy:
	go mod tidy

