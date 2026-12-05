// Package product is everything that makes the obey-voice application Nora.
package product

import (
	"embed"
	"io/fs"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceapp"

	"github.com/lancekrogers/nora/tools/weather"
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

// The two colours the logo is drawn in.
const (
	rose     = "#fb7185"
	offWhite = "#f4ecef"
)

// Nora is everything that makes the obey-voice application Nora: its name,
// its one persona, and the settings a person would otherwise have to choose.
func Nora() voiceapp.Product {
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

		// The tools she ships with beyond obey-voice's own. Each is a Go
		// function in a folder under tools/; tools/weather is the one to copy. Tools
		// a person adds without Go are YAML files in her tools folder.
		Tools: []voiceapp.Tool{weather.Tool},

		// The command line of an assistant, not of a toolkit: pick up a
		// conversation, look at or change a setting, and find out what is
		// wrong. (Nora's own test commands, listen, say and voices, are
		// handled in main before the application starts.)
		Commands: []string{"background", "continue", "resume", "sessions", "skills", "tools", "config", "persona", "models", "doctor", "paths"},

		// Her name is a wake word, not a password. Say it to get her
		// attention, then just talk; she stays in the conversation while it
		// is going and goes back to waiting after this much quiet.
		StayAwake: stayAwake,

		// The colours of her logo and README, and no others: rose for Nora
		// and her name, off-white for what you say, grey for notes, amber
		// while she is hearing you. Errors keep obey-voice's red, which the
		// README has no colour for.
		Palette: voiceapp.Palette{
			Accent: rose, Agent: rose, Select: rose, Speaking: rose,
			User: offWhite, Text: offWhite, Thinking: offWhite,
			Dim: "#8f8794", Hearing: "#fbbf24", Status: "#34d399",
			Background: "#17131a", Raised: "#1f1a23",
		},

		// Just the chat: no launcher, and a handful of commands.
		ChatOnly:     true,
		ChatCommands: []string{"/sessions", "/model", "/clear", "/compact", "/mute", "/unmute", "/copy", "/image"},

		// Chosen for the user. Each can still be changed with `nora config`.
		Defaults: map[string]any{
			"ollama_model": replyModels[0],

			// The model thinks before it answers. With thinking off it fell
			// into saying one stock line to every request, copying its own
			// earlier replies. It costs about a second before she speaks.
			"ollama_think": "true",

			// It answers to its name. The keyword model catches the name
			// when the recogniser misspells it.
			"name_summon_enabled":   true,
			"name_summon_aliases":   []string{"Norah"},
			"acoustic_name_enabled": true,
			"stt_provider":          "parakeet",

			// Echo cancellation, so it does not hear its own voice say its
			// name, and so speaking over a reply interrupts it. This is the
			// canceller every build has; the WebRTC one needs a special build.
			"voice_frontend":   "nlms",
			"barge_in_enabled": true,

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

			// Skills are how someone teaches her something new without
			// writing Go: a folder with a SKILL.md under skills/ in her
			// config directory. obey-voice's one built-in skill explains
			// obey-voice's own commands, which are not hers, so it is left
			// out. No matching model: the skills are listed to her and she
			// reads the one she needs, so a new install has no second model
			// to pull and a spoken reply waits for nothing extra. Only her own
			// folder is read, so she knows the same things wherever she is
			// started and a project she is started in cannot add any.
			"skills_enabled":         true,
			"skills_folder_only":     true,
			"skills_disabled":        []string{"obey-voice"},
			"ollama_embedding_model": "",

			// She runs from login, not from a folder someone opened a
			// terminal in, so her file and command tools need somewhere
			// of their own to start: pictures she makes and files she
			// writes land here and not in the home folder. obey-voice
			// creates it the first time. It is a starting point, not a
			// fence; `nora config set work_dir <folder>` moves it.
			"work_dir": "~/nora",
		},
	}
}
