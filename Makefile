.PHONY: build test vet tidy phase6 phase6-sandbox

build:
	go build ./cmd/...

test:
	go test -race ./tests/architecture/...

vet:
	go vet ./...

tidy:
	go mod tidy

phase6:
	go vet ./...
	go test -race ./...
	go test ./tests/architecture/...

phase6-sandbox:
	docker compose -f docker-compose.phase6.yml up --build --abort-on-container-exit
