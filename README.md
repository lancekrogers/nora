<p align="center">
  <img src="docs/assets/nora-logo.svg" width="330" alt="nora">
</p>
<p align="center"><strong>A voice assistant that answers to its name.</strong></p>
<p align="center">
  <a href="https://github.com/Obedience-Corp/festival"><img src="https://img.shields.io/badge/built%20with-Festival-7c3aed.svg" alt="Built with Festival"></a>
  <a href="https://github.com/Obedience-Corp/obey-voice"><img src="https://img.shields.io/badge/built%20on-obey--voice-fb7185?style=flat" alt="Built on obey-voice"></a>
  <img src="https://img.shields.io/badge/runs-100%25%20locally-fb7185?style=flat" alt="Runs 100% locally">
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat" alt="Go 1.26 or newer">
  <img src="https://img.shields.io/badge/status-first%20version-fbbf24?style=flat" alt="Status: first version">
</p>
<p align="center">
  <a href="#get-started">Get started</a> ·
  <a href="#talking-to-it">Talking to it</a> ·
  <a href="#test-commands">Test commands</a> ·
  <a href="#before-you-trust-it">Before you trust it</a> ·
  <a href="#how-it-relates-to-obey-voice">obey-voice</a>
</p>

**Say "Nora, ..." and it answers out loud. Speech that is not for it is ignored.** Nora is a small voice assistant built on [obey-voice](https://github.com/Obedience-Corp/obey-voice): it listens for its name, sends your request to a local model, and speaks the reply.

<p align="center">
  <img src="docs/assets/terminal.svg" width="860" alt="A terminal session: Nora hears its name, answers 'It's Paris' to a question addressed to it, and ignores a question about dinner that was not addressed to it.">
</p>
<p align="center"><em>What the terminal shows, one line per event. An illustration of the output, not a recording.</em></p>

- **Answers to its name:** "Nora, what time is it" in one breath. Talk in the room that is not addressed to it is noted and dropped.
- **Just a chat:** it opens straight into the conversation. There is no menu to learn.
- **Already set up:** one assistant, one voice, and settings chosen for you. The first chat downloads what it needs.
- **Stays local:** recognition, the wake word and the voice run on your machine, with replies from a model in Ollama.

Nora is the [obey-voice](https://github.com/Obedience-Corp/obey-voice) application running as its own product. obey-voice is the engine: the chat interface, listening, recognition, model calls, speech and echo cancellation. Nora is a short description of a product on top of it: the name, the one persona, and the choices a person would otherwise have to make. Improvements to obey-voice reach Nora by updating one dependency.

## Status

Not ready to release, and **nobody has had a spoken conversation with it yet**.

| | |
|---|---|
| Built, and its tests pass | Linux |
| A typed conversation, from a fresh install | Linux, against a stand-in for Ollama |
| The voice speaking through headphones (Harper and Annika; Zoey not yet heard) | Linux |
| `nora listen` on a real microphone | Linux |
| A spoken conversation in the chat | not yet |
| Built or run on macOS | not yet |

What is still missing before it is a product:

- **A short settings screen of its own.** `/settings` is left out for now, because obey-voice's settings screen offers far more than Nora should. Settings can be changed with `nora config`.
- **A chosen list of models.** Nora uses `lfm3:latest` because that is what it has been run against. Which models it should offer is undecided, and it does not fetch the model for you.
- **Its own colours and logo in the chat.**
- **A sign of whether she is awake.** The chat does not show it; you find out she is asleep when something is ignored.
- **The live keyword listener.** Waking depends on the recogniser transcribing "Nora" correctly. obey-voice has a keyword model that reacts to the name itself the moment it is spoken, but it is not yet wired into the chat.
- **Leftover obey-voice wording.** Some messages still say "Obey Voice" or suggest an `obey-voice` command. `nora --help` does not list Nora's own test commands (`listen`, `say`, `voices`).

## Get started

You need Go 1.26 and a C compiler (obey-voice uses cgo for audio and the speech models), a Rust toolchain on Linux (the voice server is built from source there), [Ollama](https://ollama.com) running with `lfm3:latest` pulled, and a microphone and speakers.

```sh
go build -o nora .
./nora                # opens the chat; then say: "Nora, ..."
```

The first chat checks for the speech models and installs what is missing, with a progress display: voice detection, the Parakeet recogniser, the keyword model, and the Phonon voice. `./nora models ensure` does the same ahead of time, and `./nora doctor` says what is missing.

`./nora --text` lets you type instead of speaking.

**The voice** is Phonon's Zoey, from its English pack: 37 voices, Apache 2.0, and it installs with no account. `./nora voices` lists them, `./nora say -voice Harper "Hello there"` lets you hear one, and `./nora persona edit nora --voice Harper` makes it Nora's.

Phonon's multilingual pack has 65 more voices (Annika among them). It is licensed for noncommercial use, Ollama serves it on macOS, and on Linux the download needs access approved on the [model page](https://huggingface.co/gradium/phonon-40m-multilingual). `./nora config set openai_speech_multilingual true` selects it.

<details>
<summary><strong>Echo cancellation and speakers</strong></summary>

Echo cancellation is on, so open speakers are meant to work; a headset is the cleaner test.

Nora uses obey-voice's built-in canceller (`nlms`), which every build has. obey-voice's better one (WebRTC) is only in a binary built with `-tags apm` against the `webrtc-audio-processing` library; `nora config set voice_frontend webrtc` selects it in such a build.

The built-in one also suppresses noise hard: on the development machine a quiet room read -77 dBFS through it against -54 dBFS raw. Whether that costs any recognition is not known.

</details>

## Talking to it

Her name is a wake word. Asleep, Nora ignores everything except her name. Once you have her attention you just talk, and she goes back to waiting when the conversation goes quiet.

| You say | What happens |
|---|---|
| "Nora, what time is it" | She wakes and answers. |
| "Nora" | She wakes and waits for the request. The name alone is not sent to the model. |
| "and tomorrow?" right after an answer | Answered, no name needed. Each exchange keeps her awake. |
| Something while she is speaking | Meant to interrupt her (barge-in is on), no name needed. Not tried yet. |
| Anything, 20 seconds after her last reply | Ignored, with a line in the chat saying so, until she hears her name again. |

While she is awake she answers whatever she hears, whoever says it. The 20 seconds of quiet is what limits that.

In the chat, `/help` lists the commands: `/sessions`, `/clear`, `/compact`, `/mute`, `/unmute`, `/copy`, `/image` and `/quit`.

`/sessions` saves the conversation you are in and shows the earlier ones. Enter continues the one you pick, `v` reads it, `d` deletes it, and Esc takes you back to where you were. From the command line, `nora continue` picks up the most recent conversation and `nora sessions list` shows them all.

### With no window open

```sh
./nora background install     # or: just voice install
```

Nora runs with no chat on screen, the way a home assistant does: she waits for her name, and you talk to her from across the room. `install` starts her now and at every login, and brings her back if she stops. This is built for Linux so far.

```sh
./nora background status      # running? starts at login?
./nora background stop        # until the next login, or `start`
./nora background uninstall   # stop, and do not start at login
./nora background run         # the same Nora in this terminal, until Ctrl-C
```

`install` remembers where the `nora` program was when you ran it. Run it again after rebuilding or moving Nora. What she prints, including what she heard and said, goes to your journal: `journalctl --user -u nora -f`.

Open the chat while she is running and she steps aside: she stops listening, releases the microphone and stays quiet until the chat closes, then listens again. It works in either order, and a chat that crashes lets her go too. The chat is a separate conversation; `/sessions` in the chat shows the one she was having. Not on Windows yet.

While she is asleep nothing said near her is recognised: only a small keyword listener hears the microphone, waiting for her name. When it hears it, she recognises what was just said and decides whether it was for her. After that she stays in the conversation until 20 seconds after her last reply, then goes back to sleep. Measured on a Linux desktop, asleep she uses about 3% of one processor core whether the room is quiet or people are talking, and about 1.3 GB of memory.

Things to know:

- She has only been tried with synthesised voices so far. If she misses her name too often, `nora config set acoustic_name_enabled false` goes back to recognising everything she hears and judging the words.
- Her name said within about a second of someone else's sentence is not caught. Leave a pause first.
- In the background, "stop", "goodbye" and "good night" are ordinary speech. In the chat they end the conversation.
- Starting at login has not been tried across a real logout or reboot yet, and is not built for macOS.

Nora can use obey-voice's tools (reading and writing files, running commands, searching the web) when the model asks for them. That is obey-voice's default, and it is what makes the chat useful for more than conversation. `nora config set voice_tools_enabled false` turns them off.

## Test commands

Three commands of Nora's own, for checking one part at a time:

```sh
./nora say "Hello there"      # the voice, with no microphone and no model
./nora voices                 # the voices to choose from
./nora listen                 # the wake word alone
```

`listen` runs only the microphone and the keyword model. It prints a line each time it hears the name, the input level every five seconds, and a count at the end. It answers two questions about a machine:

- **Does it hear you?** Say "Nora, ..." twenty times at your normal distance. How many were heard?
- **Does it fire by mistake?** Leave it running through ten minutes of talk that does not say the name. How many times did it fire?

`./nora listen -for 10m` stops by itself. If the level reads `silent`, the microphone is giving zeros. On macOS, allow the terminal under Privacy & Security > Microphone, and run Nora at the machine rather than over SSH.

## Before you trust it

- **"Nora" is not a clean wake word.** Measured with synthesized speech in three voices, on one continuous stream:

| Test | Result |
|---|---:|
| "Nora" heard, in 30 clips that say it | 29 / 30 |
| "We met Lenora and Eleanor at dinner" taken for it | 2 of 3 voices |
| Laura, normal, aurora, adore a, ignore: taken for it | 0 of 21 |
| False matches in 36.7 minutes of other speech | 2, both the words "nor a" |

That is about three false matches per hour of speech from the keyword model by itself. In the chat it is a second opinion beside the transcript, not the decision. Nobody has measured it with a real voice or in a real room.

- **It has tools.** See "Talking to it". Anything Nora hears that is addressed to it can lead the model to use them.

## How it relates to obey-voice

All of Nora is in `product.go`: its name, its persona and prompt (`personas/`, `prompts/`), that it opens straight into the chat, the slash commands it keeps, and its default settings. `main.go` hands that to obey-voice and adds the three test commands.

Nora has its own settings, sessions and persona in `~/.obey/agents/voice/nora`, separate from an obey-voice install on the same machine. Downloaded models are the one thing shared: every obey-voice product uses `~/.cache/obey-voice/models`, so Nora downloads nothing obey-voice already has. `nora paths` shows them.

`just deps obey-voice` moves Nora to obey-voice's current `main`.

Design notes are in the campaign under `workflow/design/nora-voice-agent` (WI-e93110) and `workflow/design/obey-voice-app-as-a-library` (WI-1550c7).

## Development

With [just](https://just.systems) installed, `just` lists everything:

```sh
just build                       # vet and build bin/nora, with a summary
just all                         # lint, test and build
just voice chat                  # talk to Nora
just voice text                  # type to Nora instead
just voice setup                 # download the speech models and the voice ahead of time
just voice say "Hello there"     # hear the voice: no microphone, no model
just voice voices                # the voices to choose from
just voice listen                # the wake word alone
just test                        # fast tests; `just test full` adds the fresh-install conversation
just deps obey-voice             # move to obey-voice's current main, then test
just check                       # format, vet, lint, tidy check, race tests, build
```

Flags for the test commands go in `.env` as `NORA_FLAGS` (see `.env.example`). Builds, tests, lint and coverage go through [Obedience Corp's build-util](https://github.com/Obedience-Corp/build-util), the dashboard obey-voice uses (`internal/buildutil`). Without just, `go build -o nora .` and `go test ./...` do the same work.

The tests need no microphone, models or Ollama. One of them builds `nora`, runs it from a fresh home directory, and holds a typed conversation against a stand-in Ollama server to check what the model is told.
