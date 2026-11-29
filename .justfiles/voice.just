# Run Nora. Every recipe builds bin/nora first.
#
# NORA_FLAGS holds flags every command should get on this machine, for example
# in .env:
#
#   NORA_FLAGS="-speech-device cpu -full-catalog=false -voice Harper"
#
# Anything after the recipe name is passed to nora as well:
#
#   just voice listen -for 10m -bell

set dotenv-load := true

binary := "bin/nora"
flags := env("NORA_FLAGS", "")

[private]
default:
    @just --list --unsorted --justfile {{source_file()}}

[private]
[no-cd]
build:
    @go build -o {{binary}} .

# Download the speech models and the voice
[no-cd]
setup *ARGS: build
    {{binary}} setup {{flags}} {{ARGS}}

# Speak a line in Nora's voice: no microphone, no model
[no-cd]
say *TEXT: build
    {{binary}} say {{flags}} {{TEXT}}

# The wake word alone: print each time the name is heard
[no-cd]
listen *ARGS: build
    {{binary}} listen {{flags}} {{ARGS}}

# Talk to Nora; MODEL is an installed Ollama model
[no-cd]
talk MODEL *ARGS: build
    {{binary}} -model {{MODEL}} {{flags}} {{ARGS}}

# List the voice names this machine serves (needs obey-voice installed)
[no-cd]
voices:
    obey-voice voices --provider openai-speech
