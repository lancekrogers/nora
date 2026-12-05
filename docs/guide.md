# Nora: the full guide

The [README](../README.md) is the short version. This is everything else: setup details, voices, echo cancellation, the test commands, the wake-word measurements and development.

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

In the chat, `/help` lists the commands: `/sessions`, `/model`, `/clear`, `/compact`, `/mute`, `/unmute`, `/copy`, `/image` and `/quit`.

`/model` lists the models Ollama has installed and marks the one in use; `/model <name>` switches to it and keeps the conversation. The choice is saved for later chats.

`/sessions` saves the conversation you are in and shows the earlier ones. Enter continues the one you pick, `v` reads it, `d` deletes it, and Esc takes you back to where you were. From the command line, `nora continue` picks up the most recent conversation and `nora sessions list` shows them all.

### One Nora, with or without a window

There is one Nora running, and the chat is a window on her. `nora` opens that window, starting her first if she is not running. Close the window (`/quit`, Ctrl-C) and she keeps listening for her name; open it again and the conversation is where you left it, including anything you said to her across the room and any job she was working on. If the window ever stops responding, Ctrl-\ closes it and leaves her alone.

```sh
./nora background install     # start her now and at every login (or: just voice install)
./nora background status      # asleep, listening or working, and how her last job ended
./nora background stop        # stop her; `nora` or `background start` brings her back
./nora background clear       # forget the conversation so far and start again
./nora background uninstall   # stop, and do not start at login
```

`install` is what makes her come back at login and after a crash; without it she runs from the first `nora` until you stop her or log out. It is built for Linux so far, and remembers where the `nora` program was when you ran it, so run it again after rebuilding or moving Nora. Started by the service, what she prints goes to your journal: `journalctl --user -u nora -f`. Started by `nora`, it goes to `background.log` in her config folder.

She has one conversation and keeps it. Stopping her, restarting her or rebooting does not start a new one: she picks up the conversation she was last in. To start again, say "Nora, start over" (or "new conversation", "forget everything"), type `/clear` in the window, or run `nora background clear`, which needs neither a window nor a microphone. Spoken, she replies first and then forgets, and nothing else tells you it happened. As it grows, older parts are summarised to keep it within what the model can hold; `/compact` does that on request.

Her tools work from `~/nora`, which is made the first time she starts: pictures she makes and files she writes land there. It is where she starts, not a limit on where she can reach. `nora config set work_dir <folder>` moves it, and takes effect the next time she starts.

She shows a desktop notification when she starts a longer job and when it finishes; set `background_notifications: false` to turn that off. If she cannot start, for example because the model is missing, she stays up, says why in `status` and in the window, and keeps trying.

While she is asleep nothing said near her is recognised: only a small keyword listener hears the microphone, waiting for her name. When it hears it, she recognises what was just said and decides whether it was for her. After that she stays in the conversation until 20 seconds after her last reply, then goes back to sleep. Measured on a Linux desktop, asleep she uses about 3% of one processor core whether the room is quiet or people are talking, and about 1.3 GB of memory.

Things to know:

- She has only been tried with synthesised voices so far. If she misses her name too often, `nora config set acoustic_name_enabled false` goes back to recognising everything she hears and judging the words.
- Her name said within about a second of someone else's sentence is not caught. Leave a pause first.
- "Goodbye", spoken or typed, closes the window if one is open. It never stops her; `nora background stop` does.
- `nora continue` and `nora --text` open a conversation of their own, and are refused while she is running. Use `/sessions` in the window to change conversation.
- Through the window, the mouse and the terminal bell do not work yet. Pictures are drawn properly in a terminal that supports them (Ghostty, kitty) and with coloured blocks elsewhere.
- Starting at login has not been tried across a real logout or reboot yet, and is not built for macOS.

Nora can use obey-voice's tools (reading and writing files, running commands, searching the web), her own `weather` tool, and any you add, when the model asks for them. That is obey-voice's default, and it is what makes the chat useful for more than conversation. `nora config set voice_tools_enabled false` turns them off.

## Teaching her something new

A skill is a folder with one file that tells Nora how to do something. No Go, and no rebuild.

```sh
mkdir -p ~/.obey/agents/voice/nora/skills/lights
```

`~/.obey/agents/voice/nora/skills/lights/SKILL.md`:

```markdown
---
name: lights
description: Turn the living-room lights on or off.
---

Run `~/bin/lights on` or `~/bin/lights off` with the shell tool, then say which you did.
```

She is told the name and description of every skill, and reads the rest of the file when a request calls for it. The description is what she goes on, so say plainly when the skill applies.

```sh
./nora skills list     # the skills she can see, and where each came from
```

A new skill is picked up the next time she starts: `nora background stop`, then `nora`. Closing and reopening the window is not enough, since she keeps running. Only this folder is read, so she knows the same skills wherever she is started.

A skill adds instructions, not a new tool: she carries it out with the tools she has, mostly the shell.

### A tool of your own

A tool is something she can call by name with arguments, the way she calls `weather`. One YAML file, and a program of yours that does the work. No Go, and no rebuild.

`~/.obey/agents/voice/nora/tools/lights.yaml`:

```yaml
name: lights
description: Turn the living-room lights on or off.
arguments:
  state:
    type: string
    enum: [on, off]
    description: Whether the lights should be on or off.
    required: true
run: [~/bin/lights, "{state}"]
timeout: 10
```

- `run` is the program and then each of its arguments as an item of its own. It is not a shell line: `{state}` is replaced inside its item, so nothing she sends can turn into a second command.
- The arguments are also given to the program as JSON on standard input and as `TOOL_ARG_STATE`, for a script that would rather read those.
- What the program prints is the result she is given. A non-zero exit is reported to her as an error, with what it printed.
- An argument's `type` is `string`, `number`, `integer` or `boolean`. What she sends is checked against the type and `enum` before the program runs.
- An argument marked `positional: true` gets `--` in front of it, so a value starting with `-` is not read as an option.
- `timeout` is in seconds, 120 at most.

```sh
./nora tools                      # every tool she has, where it came from, and any file that did not load
./nora tools run lights state=on  # try one from the terminal, without speaking
```

Like a skill, a new tool is picked up the next time she starts, and only this folder is read. A file that does not load is skipped and listed by `nora tools` and `nora doctor`; she still starts.

**A tool runs without asking.** It is your own program, run as you, each time she decides the request calls for it. Write the description so that is the right time, and do not give her a tool you would not want run on a misheard sentence.

Skill or tool? A skill for how to do something with what she already has. A tool for one action with clear arguments that should work the same way every time.

### A tool written in Go

If you are building your own assistant from Nora, tools can ship inside it. [`tools/weather`](../tools/weather/weather.go) is the worked example: a name, a description, its arguments and a Go function, listed under `Tools` in [`product.go`](../internal/product/product.go). It asks [Open-Meteo](https://open-meteo.com), which is free and needs no key; the place name asked about is sent to that service and nothing else is. Remove it from `Tools` if you would rather she did not.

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

- **It has tools.** See "Talking to it" above. Anything Nora hears that is addressed to it can lead the model to use them.

## How it relates to obey-voice

What makes her Nora is in `internal/product/`. `product.go` there has its name, her persona and prompt (`personas/`, `prompts/` beside it), that it opens straight into the chat, the slash commands it keeps, and its default settings. `main.go` hands that to obey-voice. The tools she ships with are in `tools/`, one folder each, and the three test commands are in `internal/devcmd/`.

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
