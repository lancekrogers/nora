#!/usr/bin/env just --justfile
# Nora — a voice assistant that answers to its name, built on obey-voice

set dotenv-load := true

BUILDTOOL := "go run ./internal/buildutil"
binary := "bin/nora"

# Modules
[doc('Run Nora: set up models, hear the voice, test the wake word, talk')]
mod voice '.justfiles/voice.just'

[doc('Tests (unit, race, coverage)')]
mod test '.justfiles/test.just'

[doc('Dependencies, including the obey-voice version Nora is built on')]
mod deps '.justfiles/deps.just'

# Flat dev utilities
import '.justfiles/dev.just'

[private]
default:
    #!/usr/bin/env bash
    echo "Nora — a voice assistant that answers to its name"
    echo ""
    just --list --unsorted

# Vet and compile bin/nora, with a summary (Obedience Corp build-util, as obey-voice uses)
build:
    @{{BUILDTOOL}} build

# Compile bin/nora without vetting
build-only:
    @{{BUILDTOOL}} build-only

# Lint, fast tests and build, each with its summary
all:
    @{{BUILDTOOL}} lint
    @{{BUILDTOOL}} test
    @{{BUILDTOOL}} build

# Compile bin/nora with WebRTC echo cancellation (needs webrtc-audio-processing; see obey-voice scripts/build-webrtc-apm.sh)
build-apm:
    go build -tags apm -o {{binary}} .

# Install nora into GOBIN
install:
    go install .

# Remove build output and coverage reports
clean:
    @{{BUILDTOOL}} clean
