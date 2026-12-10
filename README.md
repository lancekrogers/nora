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
  <a href="#talking-to-her">Talking to her</a> ·
  <a href="#in-the-background">In the background</a> ·
  <a href="docs/guide.md">Full guide</a>
</p>

**Say "Nora, ..." and she answers out loud. Everything else in the room is ignored.**



https://github.com/user-attachments/assets/96e92d38-0fa6-440f-8c34-9d725cf61ea8



<p align="center"><em>A real session, with sound: Nora checks the weather in Paris, sets a one-minute reminder, answers a question while it runs, then speaks up when it fires. Everything runs on one machine with a local model. The questions are spoken by a synthetic voice, and long waits are sped up 4×.</em></p>

```mermaid
flowchart LR
    A([🎙️ You]) --> B{"Nora"?}
    B -- no --> X([ignored])
    B -- yes --> C[Speech to text]
    C --> D[Local model<br/>Ollama]
    D --> E[Voice<br/>Phonon]
    E --> F([🔊 Reply])
```

| | |
|---|---|
| 🗣️ **Answers to her name** | A wake word, not a button. |
| 💬 **Just a chat** | Opens straight into the conversation. No menu. |
| ✅ **Already set up** | One assistant, one voice. The first chat downloads what it needs. |
| 🔒 **Stays local** | Hearing, the wake word, the model and the voice all run on your machine. |

## Get started

Needs Go 1.26, a C compiler, Rust (Linux), a microphone and speakers, and [Ollama](https://ollama.com) with `lfm3:latest` pulled.

```sh
go install .
nora            # opens the chat; say "Nora, ..."
```

| Command | What it does |
|---|---|
| `nora` | Open the chat |
| `nora --text` | Type instead of speaking |
| `nora continue` | Pick up the last conversation |
| `nora doctor` | Say what is missing |
| `nora config` | Look at or change a setting |

## Talking to her

| You say | What happens |
|---|---|
| "Nora, what time is it" | She wakes and answers. |
| "Nora" | She wakes and waits for your request. |
| "and tomorrow?" right after an answer | Answered. No name needed while the conversation is going. |
| Anything after 20 seconds of quiet | Ignored until she hears her name again. |

In the chat, `/help` lists the commands. `/model` shows the installed models, and `/model <name>` switches to one without losing the conversation.

## In the background

There is one Nora, and the chat is a window on her. `nora` starts her if she is not running; close the window and she keeps listening for her name. Starting at login is Linux only so far.

```sh
nora background install     # start now and at every login
nora background status
nora background stop
nora background clear       # forget the conversation so far
nora background uninstall
```

The window shows the same conversation you have with her across the room, and any job she is working on. She keeps that conversation across restarts and reboots, until you say "Nora, start over" or run `nora background clear`.

## Status

A first version, not ready to release.

| | |
|---|---|
| Spoken conversation in the chat | ✅ Linux |
| Background assistant | ✅ Linux, not yet tried across a logout |
| macOS | ❌ not built or run yet |
| Wake word with real voices in a real room | ❌ not measured |

Nora can use tools (files, commands, web search, and a `weather` tool of her own) when the model asks for them. You can add your own with one YAML file and no Go; see [Teaching her something new](docs/guide.md#teaching-her-something-new). `nora config set voice_tools_enabled false` turns them off.

## Built on obey-voice

Nora is the [obey-voice](https://github.com/Obedience-Corp/obey-voice) engine running as its own product. What makes her Nora is in [`internal/product`](internal/product/product.go): her name, persona, colours and default settings.

More in the [full guide](docs/guide.md): voices, echo cancellation, test commands, wake-word measurements and development.

## License

Nora is licensed under the [Apache License 2.0](LICENSE). She is built on [obey-voice](https://github.com/Obedience-Corp/obey-voice), which has its own license ([AGPL-3.0](https://github.com/Obedience-Corp/obey-voice/blob/main/LICENSE)); builds of Nora include obey-voice and follow its terms too.
