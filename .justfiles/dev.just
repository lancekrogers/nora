# Development utilities (imported flat into root)

# Format and vet, and lint if golangci-lint is installed
lint:
    #!/usr/bin/env bash
    set -euo pipefail
    go fmt ./...
    go vet ./...
    if ! command -v golangci-lint >/dev/null 2>&1; then
        echo "golangci-lint not installed — skipping (install: https://golangci-lint.run/welcome/install/)"
        exit 0
    fi
    # A golangci-lint built with an older Go than the one installed cannot
    # load the code at all. That is a tool problem, not a finding, so say so
    # and carry on; any other failure is a real one.
    if out="$(golangci-lint run ./... 2>&1)"; then
        [ -n "$out" ] && echo "$out"
    elif grep -q "requires newer Go version" <<<"$out"; then
        echo "golangci-lint was built with an older Go than $(go env GOVERSION) and cannot check this code — skipping (reinstall or update golangci-lint)"
    else
        echo "$out"
        exit 1
    fi

# The full pre-push check: lint, tidy check, every test with the race detector, build
check: lint
    go mod tidy -diff
    go test ./... -count=1 -race
    @go run ./internal/buildutil build
