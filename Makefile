export PATH := $(HOME)/.local/bin:$(PATH)
VULNDB ?= https://vuln.go.dev
BIN := $(CURDIR)/.smith/bin
.PHONY: doctor tools verify test

doctor:
	go run . doctor

tools:
	GOBIN="$(BIN)" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	GOBIN="$(BIN)" go install github.com/zricethezav/gitleaks/v8@v8.30.1
	GOBIN="$(BIN)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

test:
	go test ./...

verify:
	@files=$$(gofmt -l .) && { test -z "$$files" || { echo "Run gofmt on $$files"; exit 1; }; }
	go build ./...
	go vet ./...
	go test ./...
	"$(BIN)/golangci-lint" run
	"$(BIN)/govulncheck" -db "$(VULNDB)" ./...
	"$(BIN)/gitleaks" dir --redact --no-banner .
