package main

import (
	"embed"
	"io/fs"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceapp"
)

//go:embed personas/*.yaml prompts/*.yaml
var productFiles embed.FS

// replyModels are the Ollama models Nora is set up for, best first. The first
// is the one a new install uses.
//
// TODO(lance): this list is a placeholder. It holds the one model Nora has
// been run against. Nora is meant to offer only models known to work well
// with it, and which those are has not been decided.
var replyModels = []string{"lfm3:latest"}

// stayAwake is how long Nora keeps listening without her name after she was
// last addressed or last finished a reply. Long enough to think of a
// follow-up; short enough that a room's talk is not answered for long.
const stayAwake = 20 * time.Second

// nora is everything that makes the obey-voice application Nora: its name,
// its one persona, and the settings a person would otherwise have to choose.
func nora() voiceapp.Product {
	personas, err := fs.Sub(productFiles, "personas")
	if err != nil {
		panic(err)
	}
	prompts, err := fs.Sub(productFiles, "prompts")
	if err != nil {
		panic(err)
	}
	return voiceapp.Product{
		Name:    "Nora",
		Slug:    "nora",
		Command: "nora",
		Tagline: "a voice assistant that answers to its name",

		// One assistant. None of obey-voice's personas are offered.
		Personas:       personas,
		DefaultPersona: "nora",
		Prompts:        prompts,

		// The command line of an assistant, not of a toolkit: pick up a
		// conversation, look at or change a setting, and find out what is
		// wrong. (Nora's own test commands, listen, say and voices, are
		// handled in main before the application starts.)
		Commands: []string{"continue", "resume", "sessions", "config", "persona", "models", "doctor", "paths"},

		// Her name is a wake word, not a password. Say it to get her
		// attention, then just talk; she stays in the conversation while it
		// is going and goes back to waiting after this much quiet.
		StayAwake: stayAwake,

		// Just the chat: no launcher, and a handful of commands.
		ChatOnly:     true,
		ChatCommands: []string{"/sessions", "/clear", "/compact", "/mute", "/unmute", "/copy", "/image"},

		// Chosen for the user. Each can still be changed with `nora config`.
		Defaults: map[string]any{
			"ollama_model": replyModels[0],

			// It answers to its name. The keyword model catches the name
			// when the recogniser misspells it.
			"name_summon_enabled":   true,
			"name_summon_aliases":   []string{"Norah"},
			"acoustic_name_enabled": true,
			"stt_provider":          "parakeet",

			// Echo cancellation, so it does not hear its own voice say its
			// name, and so speaking over a reply interrupts it. This is the
			// canceller every build has; the WebRTC one needs a special build.
			"voice_frontend": "nlms",
			// obey-voice's loader replaces voice_frontend with what this older
			// setting says unless voice_frontend is in the user's own config
			// file, and a product default does not count as that. Without this
			// line the canceller is off, and name summon is then refused.
			"voice_frontend_enabled": true,
			"barge_in_enabled":       true,

			// The voice is Phonon's Zoey, set on the persona (Lance's choice,
			// 2026-11-29). It is in Phonon's English pack, which installs on
			// any machine with no account and is licensed Apache 2.0. The
			// voice server runs on the CPU: obey-voice would pick CUDA on any
			// machine with an NVIDIA card, which needs the CUDA toolkit to
			// build, and Phonon is small enough not to need a GPU. With no
			// second engine to fall back to, a reply waits for Phonon.
			"openai_speech_multilingual": false,
			"openai_speech_backend":      "cpu",
			"voice_fallback_provider":    "disabled",

			// obey-voice's built-in skill explains how to configure obey-voice.
			"skills_enabled": false,
		},
	}
}
