.PHONY: lint test fmt

lint:
	go tool -modfile=tools/go.mod golangci-lint run ./...

test:
	go test -v ./...

fmt:
	go fmt ./...
