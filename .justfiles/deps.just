# Dependencies. Nora is built from obey-voice's source at one pinned commit;
# it does not need an obey-voice release.

[private]
default:
    @just --list --unsorted --justfile {{source_file()}}

# Show the obey-voice version Nora is pinned to
[no-cd]
show:
    @go list -m github.com/Obedience-Corp/obey-voice

# Move to obey-voice's current main (or REF: a branch, tag or commit), then test
[no-cd]
obey-voice REF="main":
    go get github.com/Obedience-Corp/obey-voice@{{REF}}
    go mod tidy
    go build ./...
    go test ./... -count=1

# Tidy go.mod and go.sum
[no-cd]
tidy:
    go mod tidy

# Check go.mod and go.sum are tidy, without changing them
[no-cd]
check:
    go mod tidy -diff
