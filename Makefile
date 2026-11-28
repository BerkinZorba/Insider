.PHONY: test lint up

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run ./...

up:
	docker compose up -d --build
