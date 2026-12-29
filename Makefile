.PHONY: lint lint-fix format format-check test

lint:
	go vet ./...
	golangci-lint run

lint-fix:
	golangci-lint run --fix

format:
	gofmt -w .

format-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

test:
	go test ./... -race -count=1
