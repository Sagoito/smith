export PATH := $(HOME)/.local/bin:$(PATH)
VULNDB ?= https://vuln.go.dev
BIN := $(CURDIR)/.smith/bin
.PHONY: doctor tools tools-quality tools-security verify test quality tests security build-linux build-macos acceptance

doctor:
	go run . doctor

tools: tools-quality tools-security

tools-security:
	GOBIN="$(BIN)" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	GOBIN="$(BIN)" go install github.com/zricethezav/gitleaks/v8@v8.30.1

tools-quality:
	GOBIN="$(BIN)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

test: release-test metrics-test probe-test
	go test ./...

ACCEPTANCE := ^(TestRun|TestResume|TestDelivery)$$

verify: quality tests security build-linux build-macos acceptance

quality: release-test metrics-test probe-test
	@files=$$(gofmt -l .) && { test -z "$$files" || { echo "Run gofmt on $$files"; exit 1; }; }
	go build ./...
	go vet ./...
	"$(BIN)/golangci-lint" run
	sh testdata/verify-aggregate.sh

.PHONY: release-test
release-test:
	PYTHONPATH=scripts python3 -B testdata/release/test_release.py

tests:
	go test -race -count=1 -skip '$(ACCEPTANCE)' ./...

acceptance:
	@list=$$(go test -list '$(ACCEPTANCE)' ./...) && \
	  test "$$(echo "$$list" | grep '^Test' | LC_ALL=C sort | paste -sd ' ' -)" = "TestDelivery TestResume TestRun" || \
	  { echo "Expected TestDelivery, TestResume and TestRun"; exit 1; }
	go test -race -count=1 -run '$(ACCEPTANCE)' ./...

security:
	"$(BIN)/govulncheck" -db "$(VULNDB)" ./...
	"$(BIN)/gitleaks" dir --redact --no-banner .

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /dev/null .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /dev/null .

build-macos:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o /dev/null .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o /dev/null .

.PHONY: snapshot
snapshot:
	bash scripts/package.sh snapshot

.PHONY: metrics-test
metrics-test:
	PYTHONPATH=scripts python3 -B testdata/test_run_metrics.py

.PHONY: probe-test
probe-test:
	python3 -B testdata/test_probes.py
