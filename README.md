# Nora

A voice assistant you talk to by name, built on [obey-voice](https://github.com/Obedience-Corp/obey-voice). Say "Nora, ..." and it answers out loud. Speech that is not for it is ignored.

Nora is small on purpose. obey-voice does the listening, recognition, model calls, speech and echo cancellation. Nora supplies the name, the settings and what you see in the terminal. It exists to try obey-voice's name summon and live wake word with a real voice on real hardware, and to show what a product on top of obey-voice takes.

Status: first version. On Linux it has been built, its tests pass, `nora listen` has run on a real microphone, and an earlier build of `nora` (with a different voice engine) was started with the real microphone, recogniser and keyword model against a stand-in for Ollama. With the Phonon voice it has not been started successfully anywhere yet. Nobody has spoken to it yet. It has not been built or run on macOS, and it has not answered through a real model on any machine.

## What you need

- Go 1.26 and a C compiler (obey-voice uses cgo for audio and the speech models).
- [Ollama](https://ollama.com) running, with a model installed for replies.
- A microphone and speakers. Echo cancellation is on, so open speakers work; a headset is still the cleaner test.

## Build and set up

```sh
go build -o nora .
./nora setup          # downloads the speech models
```

`setup` installs voice detection, the Parakeet recogniser, the keyword model and the Phonon voice. Models already installed by obey-voice are reused. Hearing is installed first, so `nora listen` works even if the voice step fails.

**The voice is Phonon's "Annika".** Three things to know about it:

- Annika is in Phonon's multilingual pack only, not the English one. On macOS, Ollama serves it as `phonon:40m-multilingual`. On Linux, obey-voice builds and runs its own Phonon server, and downloading the multilingual weights needs access granted on its Hugging Face page and `hf auth login`.
- The multilingual pack is licensed CC BY-NC 4.0: noncommercial use only. The English pack is Apache 2.0.
- The catalog lists Annika as a German voice ("a sparky, attentive German adult voice"). How it sounds speaking English has not been heard yet.

To use the English pack instead: `./nora -full-catalog=false -voice Harper` (and the same flags for `setup`). `obey-voice voices --provider openai-speech` lists the names a machine serves.

**Echo cancellation.** A plain `go build` uses obey-voice's built-in canceller (`nlms`). obey-voice's better one (WebRTC) is only in a binary built with `-tags apm` against the `webrtc-audio-processing` library; see `scripts/build-webrtc-apm.sh` in obey-voice. Nora uses WebRTC when it was built that way and says which it is using at startup. The built-in one also suppresses noise hard: on the development machine a quiet room read -77 dBFS through it against -54 dBFS raw. Whether that costs the keyword model any hits is not known.

## The wake word alone

```sh
./nora listen
```

This runs only the microphone and the keyword model. It prints a line each time it hears the name, the input level every five seconds, and a count at the end. Use it to answer two questions on a machine before anything else:

- Say "Nora, ..." twenty times at your normal distance. How many were heard?
- Leave it running through ten minutes of talk that does not say the name. How many times did it fire?

If the level reads `silent`, the microphone is giving zeros. On macOS, allow the terminal under Privacy & Security > Microphone, and run Nora at the machine rather than over SSH.

`./nora listen -for 10m` stops by itself. `-bell` rings the terminal bell on each hit.

## Talking to it

```sh
./nora -model <an installed Ollama model>
```

The terminal shows what happened, one line each:

```
09:41:07.2  * name heard (nora)
09:41:09.8  heard: Nora, what's the capital of France?
09:41:10.6  nora: It's Paris.
09:41:15.3  heard: what's for dinner tonight?
09:41:15.3  note: Not addressed to Nora — ignored: “what's for dinner tonight?”
```

How it decides what is meant for it:

- **Name and request together** ("Nora, what time is it") is always answered.
- **Name, pause, request** ("Nora" ... "what time is it") works because hearing the name keeps it listening for 8 seconds. `-wake 0` turns that off; `-wake 15s` lengthens it.
- **An answer to its own question** needs no name for 10 seconds after it stops speaking. `-follow-up 0` turns that off.
- **Speaking over a reply** is meant to interrupt it (barge-in is on). Not tried yet, including whether talk that is not for Nora also cuts a reply short.

Other flags: `-name` and `-aliases` change what it answers to, `-voice` picks a Phonon voice, `-device` picks a microphone.

## What to know before trusting it

- **It has no tools.** It can talk and nothing else. The settings that would give the model shell or file access are switched off in code, whatever obey-voice's own config says.
- **The wake window answers more than it should.** While it is open, anything anyone says is answered. And the keyword model takes some other words for the name.
- **"Nora" is not a clean wake word.** Measured with synthesized speech in three voices, on one continuous stream:

  | | Result |
  |---|---:|
  | "Nora" heard, 30 clips that say it | 29 / 30 |
  | "We met Lenora and Eleanor at dinner" taken for it | 2 of 3 voices |
  | Laura, normal, aurora, adore a, ignore: taken for it | 0 of 21 |
  | False matches in 36.7 minutes of other speech | 2, both the words "nor a" |

  That is about three false matches per hour of speech. Nobody has measured it with a real voice or in a real room.
- **Names heard while Nora is speaking are ignored** for the cue, so its own voice cannot wake it.

## How it relates to obey-voice

Nora starts from obey-voice's built-in defaults (`config.Defaults()`), so the machine's obey-voice config does not change how it behaves. It takes four things from that config: the models directory, the Ollama address, and the default model and microphone. `OLLAMA_HOST` and `MODELS_DIR` in the environment override the first two.

It shares obey-voice's models directory and install directory; obey-voice has no way to give an embedding program its own. Starting Nora and letting it idle wrote nothing there. What a conversation writes there has not been checked.

Found while building this, and since fixed in obey-voice: a stale checksum that blocked the Kokoro voice download (the archive is now hosted by obey-voice), no defaults-only config, and missing documentation for prompts directories and the echo cancellation build. Still open there: an embedding program cannot have its own install directory, and the WebRTC canceller needs a special build.

Design notes are in the campaign under `workflow/design/nora-voice-agent` (WI-e93110).

## Tests

```sh
go test ./...
```

The tests need no microphone, models or Ollama. One of them starts the real obey-voice agent against a stand-in Ollama server and checks what the model is sent: Nora's own prompt and no tools.
