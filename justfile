#!/usr/bin/env just --justfile
# Nora — a voice assistant that answers to its name, built on obey-voice

set dotenv-load := true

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

# Compile bin/nora with obey-voice's built-in echo canceller
build:
    go build -o {{binary}} .

# Compile bin/nora with WebRTC echo cancellation (needs webrtc-audio-processing; see obey-voice scripts/build-webrtc-apm.sh)
build-apm:
    go build -tags apm -o {{binary}} .

# Install nora into GOBIN
install:
    go install .

# Remove build output
clean:
    rm -rf bin
