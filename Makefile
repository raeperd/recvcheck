.PHONY: clean lint test build corpus

default: clean lint test build

clean:
	rm -rf coverage.txt

build:
	go build -ldflags "-s -w" -trimpath ./cmd/recvcheck/

test: clean
	go test -race -coverprofile=coverage.txt .
	go test -race ./cmd/...

lint:
	golangci-lint run

corpus:
	@./scripts/corpus-diff.sh $(BASE)
