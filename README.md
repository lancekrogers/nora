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
  <a href="#the-wake-word-alone">Wake word</a> ·
  <a href="#before-you-trust-it">Before you trust it</a> ·
  <a href="#how-it-relates-to-obey-voice">obey-voice</a>
</p>

**Say "Nora, ..." and it answers out loud. Speech that is not for it is ignored.** Nora is a small voice assistant built on [obey-voice](https://github.com/Obedience-Corp/obey-voice): it listens for its name, sends your request to a local model, and speaks the reply.

<p align="center">
  <img src="docs/assets/terminal.svg" width="860" alt="A terminal session: Nora hears its name, answers 'It's Paris' to a question addressed to it, and ignores a question about dinner that was not addressed to it.">
</p>
<p align="center"><em>What the terminal shows, one line per event. An illustration of the output, not a recording.</em></p>

- **Answers to its name:** "Nora, what time is it" in one breath, or the name, a pause, then the request.
- **Ignores the rest:** talk in the room that is not addressed to it is noted and dropped.
- **Follows up:** after it asks you something, your answer needs no name.
- **Stays local:** recognition, the wake word and the voice run on your machine, with replies from a model in Ollama.
- **Can only talk:** it has no tools. It cannot run commands, read files or change anything on the computer.

Nora is small on purpose. obey-voice does the listening, recognition, model calls, speech and echo cancellation; Nora supplies the name, the settings and what you see in the terminal. It exists to try obey-voice's name summon and live wake word with a real voice on real hardware, and to show what a product on top of obey-voice takes.

## Status

First version, and **nobody has spoken to it yet**.

| | |
|---|---|
| Built, and its tests pass | Linux |
| `nora listen` on a real microphone | Linux |
| `nora` started with the real microphone, recogniser and keyword model | Linux, against a stand-in for Ollama, in an earlier build with a different voice engine |
| `nora` started with the Phonon voice | not yet, on any machine |
| A reply from a real model | not yet, on any machine |
| Built or run on macOS | not yet |

## Get started

You need Go 1.26 and a C compiler (obey-voice uses cgo for audio and the speech models), [Ollama](https://ollama.com) running with a model installed for replies, and a microphone and speakers.

```sh
go build -o nora .
./nora setup                                   # downloads the speech models
./nora -model <an installed Ollama model>      # then say: "Nora, ..."
```

`setup` installs voice detection, the Parakeet recogniser, the keyword model and the Phonon voice. Models obey-voice already installed are reused. Hearing is installed first, so `nora listen` works even if the voice step fails.

**Voices.** Nora speaks with Phonon. The default voice is Harper, from Phonon's English pack: 37 voices, Apache 2.0, and it installs on any machine. `./nora voices` lists them, and `-voice NAME` picks one, for `setup` as well as for talking. `./nora say -voice Zoey "Hello there"` lets you hear one.

> [!NOTE]
> **Annika and the other non-English voices** are in Phonon's multilingual pack, and `-voice Annika` selects that pack by itself.
> - It is licensed CC BY-NC 4.0: noncommercial use only.
> - On macOS, Ollama serves it. On Linux, obey-voice runs its own Phonon server and the download needs access approved on the [model page](https://huggingface.co/gradium/phonon-40m-multilingual) and `hf auth login`. Ollama on Linux cannot run it.
> - Annika is a German voice. Nobody has heard it through Nora yet.

<details>
<summary><strong>Echo cancellation and speakers</strong></summary>

Echo cancellation is on, so open speakers work; a headset is still the cleaner test.

A plain `go build` uses obey-voice's built-in canceller (`nlms`). obey-voice's better one (WebRTC) is only in a binary built with `-tags apm` against the `webrtc-audio-processing` library; see `scripts/build-webrtc-apm.sh` in obey-voice. Nora uses WebRTC when it was built that way and says which it is using at startup.

The built-in one also suppresses noise hard: on the development machine a quiet room read -77 dBFS through it against -54 dBFS raw. Whether that costs the keyword model any hits is not known.

</details>

## Talking to it

```sh
./nora -model <an installed Ollama model>
```

How it decides what is meant for it:

| You say | What happens |
|---|---|
| "Nora, what time is it" | Always answered: the name and the request came together. |
| "Nora" ... "what time is it" | Answered: hearing the name keeps it listening for 8 seconds. |
| An answer to Nora's own question | Needs no name for 10 seconds after it stops speaking. |
| Anything else | Noted in the terminal and ignored. |
| Something while Nora is speaking | Meant to interrupt it (barge-in is on). Not tried yet, including whether talk that is not for Nora also cuts a reply short. |

<details>
<summary><strong>Options</strong></summary>

| Option | Meaning |
|---|---|
| `-model MODEL` | Ollama model for replies (default: obey-voice's `ollama_model`) |
| `-name NAME` | the name it answers to (default `Nora`) |
| `-aliases A,B` | other spellings of the name the recogniser produces (default `Norah`) |
| `-voice VOICE` | Phonon voice (default `Harper`); `nora voices` lists them |
| `-speech-device DEVICE` | Linux only: run the voice on `cpu`, `vulkan` or `cuda`. obey-voice picks `cuda` whenever an NVIDIA card is present, which needs the CUDA toolkit; `cpu` always works |
| `-device NAME` | microphone (default: the system's) |
| `-wake DURATION` | how long the name alone keeps it listening (default 8 s; `0` means the request must come with the name) |
| `-follow-up DURATION` | how long after a reply an answer needs no name (default 10 s; `0` turns it off) |
| `-bell` | ring the terminal bell when the name is heard |
| `-unchecked` | start even when a model was not installed and verified by `setup` |
| `-for DURATION` | with `listen`: stop after this long |

`OLLAMA_HOST` and `MODELS_DIR` in the environment override the Ollama address and the models directory.

</details>

## The wake word alone

```sh
./nora listen
```

This runs only the microphone and the keyword model. It prints a line each time it hears the name, the input level every five seconds, and a count at the end. Use it to answer two questions on a machine before anything else:

- **Does it hear you?** Say "Nora, ..." twenty times at your normal distance. How many were heard?
- **Does it fire by mistake?** Leave it running through ten minutes of talk that does not say the name. How many times did it fire?

`./nora listen -for 10m` stops by itself. `-bell` rings the terminal bell on each hit.

If the level reads `silent`, the microphone is giving zeros. On macOS, allow the terminal under Privacy & Security > Microphone, and run Nora at the machine rather than over SSH.

## Before you trust it

- **It has no tools.** It can talk and nothing else. The settings that would give the model shell or file access are switched off in code, whatever obey-voice's own config says.
- **The wake window answers more than it should.** While it is open, anything anyone says is answered. And the keyword model takes some other words for the name.
- **Names heard while Nora is speaking are ignored** for the cue, so its own voice cannot wake it.
- **"Nora" is not a clean wake word.** Measured with synthesized speech in three voices, on one continuous stream:

| Test | Result |
|---|---:|
| "Nora" heard, in 30 clips that say it | 29 / 30 |
| "We met Lenora and Eleanor at dinner" taken for it | 2 of 3 voices |
| Laura, normal, aurora, adore a, ignore: taken for it | 0 of 21 |
| False matches in 36.7 minutes of other speech | 2, both the words "nor a" |

That is about three false matches per hour of speech. Nobody has measured it with a real voice or in a real room.

## How it relates to obey-voice

Nora starts from obey-voice's built-in defaults (`config.Defaults()`), so the machine's obey-voice config does not change how it behaves. It takes four things from that config: the models directory, the Ollama address, and the default model and microphone.

It shares obey-voice's models directory and install directory; obey-voice has no way to give an embedding program its own. Starting Nora and letting it idle wrote nothing there. What a conversation writes there has not been checked.

<details>
<summary><strong>Found while building this</strong></summary>

Since fixed in obey-voice:

- **Stale Kokoro checksum:** fresh installs of that voice failed; the archive is now hosted by obey-voice.
- **Config:** there was no defaults-only config. `config.Defaults()` now exists and Nora uses it.
- **Docs:** the prompts directory layout (`<kind>/<name>.yaml`) and the echo cancellation build were undocumented for embedding programs.

Still open there:

- **WebRTC canceller:** it needs a build tag and a system library, which a program that just imports obey-voice does not get.
- **Install directory:** an embedding program cannot have its own.

Handled in Nora:

- **Skills:** instructions obey-voice adds to a request when the user's words match one are on by default and independent of the tools switch. Nora sets `SkillsEnabled` to false.

</details>

Design notes are in the campaign under `workflow/design/nora-voice-agent` (WI-e93110).

## Development

With [just](https://just.systems) installed, `just` lists everything:

```sh
just build                       # bin/nora
just voice setup                 # download the speech models and the voice
just voice say "Hello there"     # hear the voice: no microphone, no model
just voice voices                # the voices to choose from
just voice listen                # the wake word alone
just voice talk <ollama model>   # talk to Nora
just test                        # unit tests; also `just test race`, `just test cover`
just deps obey-voice             # move to obey-voice's current main, then test
just check                       # format, vet, lint, tidy check, race tests, build
```

Flags a machine always needs go in `.env` as `NORA_FLAGS` (see `.env.example`), and every `just voice` command picks them up. Without just, `go build -o nora .` and `go test ./...` do the same work.

The tests need no microphone, models or Ollama. One of them starts the real obey-voice agent against a stand-in Ollama server and checks what the model is sent: Nora's own prompt and no tools.
