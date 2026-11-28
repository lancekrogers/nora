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
}

func defaultSettings() settings {
	return settings{name: "Nora", aliases: []string{"Norah"}, wake: 8 * time.Second, followUp: 10 * time.Second}
}

// noraConfig turns the machine's obey-voice settings into Nora's. Everything
// name summon and the wake word depend on is set here, whatever the file on
// disk says, so Nora behaves the same on every machine. What is kept from
// base is where things are: the models directory, the Ollama host, and the
// model and microphone when the command line names none.
func noraConfig(base *config.Config, s settings) (*config.Config, error) {
	cfg := base.Clone()

	cfg.AgentName = s.name
	cfg.Persona = "nora"
	cfg.ActivePersona = ""
	cfg.NameSummonEnabled = true
	cfg.NameSummonAliases = s.aliases
	cfg.AcousticNameEnabled = true

	// Name summon needs echo cancellation, or Nora hears its own voice say
	// its name. Barge-in is what makes "Nora, stop" work over a reply.
	cfg.VoiceFrontend = config.VoiceFrontendWebRTC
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

	if s.model != "" {
		cfg.OllamaModel = s.model
	}
	if s.voice != "" {
		cfg.TTSVoice = s.voice
	}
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
