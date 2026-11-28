# Nora

A voice assistant you talk to by name, built on [obey-voice](https://github.com/Obedience-Corp/obey-voice). Say "Nora, ..." and it answers out loud. Speech that is not for it is ignored.

Nora is small on purpose. obey-voice does the listening, recognition, model calls, speech and echo cancellation. Nora supplies the name, the settings and what you see in the terminal. It exists to try obey-voice's name summon and live wake word with a real voice on real hardware, and to show what a product on top of obey-voice takes.

Status: first version. It has been built and tested on Linux without a person speaking to it. It has not been built or run on macOS, and the full talking loop has not been run against a real model on any machine.

## What you need

- Go 1.26 and a C compiler (obey-voice uses cgo for audio and the speech models).
- [Ollama](https://ollama.com) running, with a model installed for replies.
- A microphone and speakers. Echo cancellation is on, so open speakers work; a headset is still the cleaner test.

## Build and set up

```sh
go build -o nora .
./nora setup          # downloads the speech models
```

`setup` downloads voice detection, the Parakeet recogniser, the keyword model and the Kokoro voice into obey-voice's models directory. Models already installed by obey-voice are reused.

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
- **"Nora, stop"** over a reply stops it.

Other flags: `-name` and `-aliases` change what it answers to, `-voice` picks a Kokoro voice, `-device` picks a microphone.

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

Nora reads obey-voice's settings for where things are (models directory, Ollama address, default model and microphone) and overrides everything that affects behaviour. It shares obey-voice's models directory. obey-voice has no public way to give an embedding program its own install directory, so anything the library saves while Nora talks goes where obey-voice's own files go. What that is has not been checked with a real run.

Design notes are in the campaign under `workflow/design/nora-voice-agent` (WI-e93110).

## Tests

```sh
go test ./...
```

The tests need no microphone, models or Ollama. One of them starts the real obey-voice agent against a stand-in Ollama server and checks what the model is sent: Nora's own prompt and no tools.
