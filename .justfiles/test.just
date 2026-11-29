# Tests. None of them needs a microphone, models or Ollama.
BUILDTOOL := "go run ./internal/buildutil"

[private]
default: unit

# Fast tests, with a summary. Skips the one that builds nora and talks to it
[no-cd]
unit:
    @{{BUILDTOOL}} test

# Every test, including the fresh-install conversation
[no-cd]
full *ARGS:
    go test ./... -count=1 {{ARGS}}

# Every test with the race detector
[no-cd]
race:
    go test ./... -count=1 -race

# Coverage summary, with reports left in coverage/
[no-cd]
cover:
    @{{BUILDTOOL}} coverage

# One test by name, verbosely
[no-cd]
one NAME:
    go test ./... -count=1 -v -run '{{NAME}}'
