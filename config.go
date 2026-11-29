package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// Prompt documents, laid out the way obey-voice reads a prompts directory:
// prompts/<kind>/<name>.yaml.
//
//go:embed prompts
var promptFiles embed.FS

// settings are what the command line can change.
type settings struct {
	name    string
	aliases []string
	model   string
	voice   string
	device  string
	// wake is how long the gate stays open after the name is heard live.
	// Zero turns the wake window off: the name then only gives the cue.
	wake time.Duration
	// followUp is how long after a reply an answer needs no name.
	followUp time.Duration
	// frontend is the echo canceller: see pickFrontend.
	frontend string
}

// pickFrontend chooses the echo canceller. WebRTC's is the better one, but
// obey-voice only has it in a binary built with -tags apm against the
// webrtc-audio-processing library. A plain `go build` gets obey-voice's own
// (nlms), which needs nothing installed.
func pickFrontend(base *config.Config) string {
	probe := base.Clone()
	probe.VoiceFrontend = config.VoiceFrontendWebRTC
	frontend, err := voiceagent.NewVoiceFrontend(probe)
	if err != nil {
		return config.VoiceFrontendNLMS
	}
	if frontend != nil {
		_ = frontend.Close()
	}
	return config.VoiceFrontendWebRTC
}

func defaultSettings() settings {
	return settings{name: "Nora", aliases: []string{"Norah"}, voice: "af_heart", wake: 8 * time.Second, followUp: 10 * time.Second,
		frontend: config.VoiceFrontendNLMS}
}

// noraConfig turns the machine's obey-voice settings into Nora's. Everything
// name summon, the wake word and the model's reach depend on is set here,
// whatever the file on disk says. It starts from the machine's settings
// because obey-voice offers no defaults-only config, and that is also where
// the models directory, the Ollama host, and the default model and microphone
// come from. Every other setting the machine's obey-voice config changed
// (voice detection thresholds, context size and so on) is inherited.
func noraConfig(base *config.Config, s settings) (*config.Config, error) {
	cfg := base.Clone()

	cfg.AgentName = s.name
	cfg.Persona = "nora"
	cfg.ActivePersona = ""
	cfg.NameSummonEnabled = true
	cfg.NameSummonAliases = s.aliases
	cfg.AcousticNameEnabled = true

	// Name summon needs echo cancellation, or Nora hears its own voice say
	// its name. Barge-in lets speech over a reply interrupt it.
	cfg.VoiceFrontend = s.frontend
	cfg.BargeInEnabled = true

	// Recognition, the model and speech are separate and local.
	cfg.STTProvider = config.STTProviderParakeet
	cfg.STTMode = ""
	cfg.BrainProvider = "ollama"
	cfg.TTSProvider = "kokoro"
	cfg.TTSFallbackProvider = "kokoro"

	// Nora only talks. With a wake window the room can reach the model, so
	// the model must not be able to reach the machine.
	cfg.VoiceToolsEnabled = false
	cfg.VoiceWorkEnabled = false
	cfg.VoiceWorkers = nil
	cfg.GroupParticipationEnabled = false
	cfg.BackchannelEnabled = false
	// Skills are instructions obey-voice splices into a request when the
	// user's words match one, tools or no tools. Nora has none of its own and
	// must not pick up the machine's, nor ask Ollama to embed a catalog.
	cfg.SkillsEnabled = false
	cfg.OllamaEmbeddingModel = ""

	if s.model != "" {
		cfg.OllamaModel = s.model
	}
	// The machine's tts_voice may belong to another speech provider.
	cfg.TTSVoice = s.voice
	if s.device != "" {
		cfg.InputDevice = s.device
	}
	if strings.TrimSpace(cfg.OllamaModel) == "" {
		return nil, fmt.Errorf("no model: pass -model with an Ollama model that is installed (see `ollama list`)")
	}
	return cfg, nil
}

// noraOptions are the library switches that go with noraConfig.
func noraOptions(cfg *config.Config, s settings, promptsDir string) voiceagent.Options {
	return voiceagent.Options{
		Config:             cfg,
		PromptsDir:         promptsDir,
		NameSummonLive:     true,
		NameSummonWake:     s.wake,
		NameSummonFollowUp: s.followUp,
	}
}

// writePrompts puts Nora's prompt documents where obey-voice can read them
// and returns that directory. They are rewritten on every start, so an old
// copy never outlives the binary it came with.
func writePrompts() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return writePromptsTo(filepath.Join(cache, "nora", "prompts"))
}

func writePromptsTo(dir string) (string, error) {
	err := fs.WalkDir(promptFiles, "prompts", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(path, "prompts")))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := promptFiles.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	return dir, err
}

// keywordModelDir is where obey-voice installs the keyword model.
func keywordModelDir(cfg *config.Config) string {
	return filepath.Join(config.ModelsDirFrom(cfg), config.AcousticNameModelDir)
}
