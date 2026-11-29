# Tests. None of them needs a microphone, models or Ollama.

[private]
default: unit

# Unit tests
[no-cd]
unit *ARGS:
    go test ./... -count=1 {{ARGS}}

# Unit tests with the race detector
[no-cd]
race:
    go test ./... -count=1 -race

# Coverage summary, with the profile left in bin/cover.out
[no-cd]
cover:
    @mkdir -p bin
    go test ./... -count=1 -coverprofile=bin/cover.out
    go tool cover -func=bin/cover.out | tail -1

# One test by name, verbosely
[no-cd]
one NAME:
    go test ./... -count=1 -v -run '{{NAME}}'
