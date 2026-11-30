# Run Nora. Every recipe builds bin/nora first.
#
# NORA_FLAGS holds flags the test commands (say, listen) should get on this
# machine, for example in .env:
#
#   NORA_FLAGS="-voice Zoey"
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
    @go run ./internal/buildutil build-only > /dev/null || go run ./internal/buildutil build-only

# Talk to Nora: opens the chat
[no-cd]
chat *ARGS: build
    {{binary}} {{ARGS}}

# Nora with no window, in this terminal: she answers to her name until Ctrl-C
[no-cd]
background: build
    {{binary}} background run

# Have Nora start at login and run in the background from now (Linux)
[no-cd]
install: build
    {{binary}} background install

# Stop background Nora and do not start her at login
[no-cd]
uninstall: build
    {{binary}} background uninstall

# Is background Nora running, and does she start at login
[no-cd]
status: build
    {{binary}} background status

# Type to Nora instead of speaking (replies are still spoken)
[no-cd]
text *ARGS: build
    {{binary}} --text {{ARGS}}

# Download the speech models and the voice now, not on the first chat
[no-cd]
setup: build
    {{binary}} models ensure

# What is installed, and what is missing
[no-cd]
doctor: build
    {{binary}} doctor

# Speak a line in Nora's voice: no microphone, no model
[no-cd]
say *TEXT: build
    {{binary}} say {{flags}} {{TEXT}}

# The wake word alone: print each time the name is heard
[no-cd]
listen *ARGS: build
    {{binary}} listen {{flags}} {{ARGS}}

# List the voices Nora can speak with
[no-cd]
voices: build
    {{binary}} voices
