.PHONY: lint test fmt

lint:
	go tool golangci-lint run ./...

test:
	go test -v ./...

fmt:
	go fmt ./...
