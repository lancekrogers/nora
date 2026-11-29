package main

import (
	"embed"
	"fmt"
	"io"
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
	// voice is a Phonon voice name. Which of Phonon's two packs it comes
	// from follows from the name: see needsFullCatalog.
	voice string
	// speechDevice is where obey-voice's own Phonon server runs on Linux:
	// cpu, vulkan or cuda. Empty lets obey-voice choose, and it chooses cuda
	// whenever an NVIDIA device exists, which then needs the CUDA toolkit to
	// build. Phonon is small enough that cpu is a safe answer.
	speechDevice string
	device       string
	// wake is how long the gate stays open after the name is heard live.
	// Zero turns the wake window off: the name then only gives the cue.
	wake time.Duration
	// followUp is how long after a reply an answer needs no name.
	followUp time.Duration
	// frontend is the echo canceller: see pickFrontend.
	frontend string
}

// defaultVoice is Annika, from Phonon's multilingual pack (Lance's choice,
// 2026-11-28; Nora is noncommercial). englishDefaultVoice is the one to fall
// back on where that pack cannot be had: it installs with no account.
const (
	defaultVoice        = "Annika"
	englishDefaultVoice = "Harper"
)

// englishVoices are the 37 voices of Phonon's English pack, as listed in
// Gradium's catalog (gradium/phonon-voices, language "en"). Every other
// voice, such as the German "Annika", is only in the multilingual pack: 102
// voices, licensed CC BY-NC 4.0 for noncommercial use, served by Ollama on
// macOS and needing approved access on Hugging Face on Linux.
var englishVoices = []string{
	"Alfie", "Azgorath", "Bryony", "Captain Silas Blackwater", "Delia", "Easton", "Edwin", "Elodie-Rose",
	"Everly", "Fairy Godmother", "Fennick the Young Elf", "Freya", "Grub the Ogre", "Hadley", "Harper", "Hugh",
	"Imogen", "Juniper", "Lottie", "Maeve", "Master Aldric", "Micah", "Miles", "Morwenna of the Deep",
	"Old Mortlake", "Pippa", "Preston", "Russell", "Sir Bramwell", "Spencer", "Teddy", "The Snow Queen",
	"The Thing Under the Stairs", "Toby", "Trevor", "Vyrmathrax the Ancient", "Zoey",
}

// needsFullCatalog reports whether voice is outside the English pack. Names
// are matched the way the speech server matches them, without regard to case.
// "default" is each pack's own unnamed voice, so it stays on the English one.
func needsFullCatalog(voice string) bool {
	voice = strings.TrimSpace(voice)
	if voice == "" || strings.EqualFold(voice, config.DefaultOpenAISpeechVoice) {
		return false
	}
	for _, english := range englishVoices {
		if strings.EqualFold(voice, english) {
			return false
		}
	}
	return true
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
	return settings{name: "Nora", aliases: []string{"Norah"}, voice: defaultVoice, wake: 8 * time.Second, followUp: 10 * time.Second,
		frontend: config.VoiceFrontendNLMS}
}

// noraConfig builds Nora's settings. It starts from obey-voice's built-in
// defaults, so nothing in the machine's obey-voice config changes how Nora
// behaves. From the machine it takes only where things are: the models
// directory, the Ollama host, and the model and microphone when the command
// line names none.
func noraConfig(machine *config.Config, s settings) (*config.Config, error) {
	cfg := config.Defaults()
	cfg.ModelsDir = machine.ModelsDir
	cfg.OllamaHost = machine.OllamaHost
	cfg.OllamaModel = machine.OllamaModel
	cfg.InputDevice = machine.InputDevice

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
	// Speech is Phonon, through obey-voice's openai-speech provider: served
	// by Ollama on macOS and by obey-voice's own Phonon runtime on Linux.
	// There is no second voice to fall back to, so a reply waits for Phonon.
	cfg.TTSProvider = config.OpenAISpeechProviderName
	cfg.TTSFallbackProvider = "disabled"
	cfg.OpenAISpeechVoice = s.voice
	cfg.OpenAISpeechMultilingual = needsFullCatalog(s.voice)
	if s.speechDevice != "" {
		cfg.OpenAISpeechBackend = s.speechDevice
	}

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

// printVoices lists what -voice accepts.
func printVoices(out io.Writer) {
	fmt.Fprintln(out, "English pack (installs anywhere, Apache 2.0):")
	for _, voice := range englishVoices {
		fmt.Fprintf(out, "  %s\n", voice)
	}
	fmt.Fprintln(out, "\nMultilingual pack (65 more voices in German, Spanish, French and Portuguese; noncommercial licence):")
	fmt.Fprintf(out, "  %s (default), a German voice, and any other name from Gradium's Phonon catalog.\n", defaultVoice)
	fmt.Fprintln(out, "  On macOS Ollama serves this pack. On Linux it needs access approved at")
	fmt.Fprintln(out, "  https://huggingface.co/gradium/phonon-40m-multilingual and `hf auth login`.")
	fmt.Fprintf(out, "\nChoose one with -voice, for setup as well:  nora setup -voice %s   nora -voice %s -model ...\n", englishDefaultVoice, englishDefaultVoice)
	fmt.Fprintln(out, "Hear one:  nora say -voice Zoey \"Hello there\"")
}
