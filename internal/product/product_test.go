package product

import (
	"slices"
	"testing"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"

	"github.com/lancekrogers/nora/internal/devcmd"
)

// The product record is what makes the application Nora. These are the
// choices made for the user, so a change to any of them should be deliberate.
func TestNoraIsOneAssistantAlreadyConfigured(t *testing.T) {
	product := Nora()
	if product.Name != "Nora" || product.Slug != "nora" || product.Command != "nora" || !product.ChatOnly {
		t.Errorf("product = %q %q %q chat-only=%v", product.Name, product.Slug, product.Command, product.ChatOnly)
	}
	// The name is a wake word: she stays in the conversation for a while.
	if product.StayAwake < 10*time.Second || product.StayAwake > time.Minute {
		t.Errorf("stay-awake window = %s", product.StayAwake)
	}
	if product.DefaultPersona != "nora" {
		t.Errorf("starting persona = %q", product.DefaultPersona)
	}
	for key, want := range map[string]any{
		"name_summon_enabled": true, "acoustic_name_enabled": true, "stt_provider": "parakeet",
		"voice_frontend": "nlms", "barge_in_enabled": true,
		"openai_speech_multilingual": false, "openai_speech_backend": "cpu",
		"skills_enabled": true, "ollama_embedding_model": "", "ollama_model": replyModels[0], "ollama_think": "true",
	} {
		if got := product.Defaults[key]; got != want {
			t.Errorf("default %s = %v, want %v", key, got, want)
		}
	}
	// It answers to its name, so it must not be able to hear itself say it.
	if product.Defaults["voice_frontend"] == "off" {
		t.Error("name summon with no echo cancellation: Nora would summon itself")
	}
	// Her logo's two colours, and every role named except errors.
	if p := product.Palette; p.Accent != "#fb7185" || p.Agent != p.Accent || p.User != "#f4ecef" || p.Error != "" ||
		p.Dim == "" || p.Hearing == "" || p.Status == "" || p.Background == "" || p.Raised == "" {
		t.Errorf("palette = %+v", p)
	}
	if !slices.Contains(product.Defaults["name_summon_aliases"].([]string), "Norah") {
		t.Errorf("aliases = %v", product.Defaults["name_summon_aliases"])
	}
	if len(replyModels) == 0 {
		t.Fatal("Nora has no reply model to offer")
	}

	// The same settings as the application loads them. `config get` printed
	// "voice_frontend = nlms" while the loader had turned it off, and name
	// summon was then refused: Nora answered everything she heard.
	config.SetProductForTest(t, product)
	config.SetConfigDirForTest(t, t.TempDir())
	for name, cfg := range map[string]*config.Config{"a load": mustLoad(t), "the defaults": config.Defaults()} {
		if config.VoiceFrontendOf(cfg) != config.VoiceFrontendNLMS || config.NameSummonSelfTriggerRisk(cfg) {
			t.Errorf("%s: echo cancellation is %q, so name summon would be refused", name, config.VoiceFrontendOf(cfg))
		}
		if !cfg.NameSummonEnabled || !cfg.AcousticNameEnabled || !cfg.SkillsEnabled {
			t.Errorf("%s: summon=%v keyword=%v skills=%v", name, cfg.NameSummonEnabled, cfg.AcousticNameEnabled, cfg.SkillsEnabled)
		}
		// Her own skills, without obey-voice's built-in one and without a
		// second model to match them.
		if !cfg.SkillsFolderOnly {
			t.Errorf("%s: skills are read from the directory she is started in", name)
		}
		if len(cfg.SkillsDisabled) != 1 || cfg.SkillsDisabled[0] != "obey-voice" || cfg.OllamaEmbeddingModel != "" {
			t.Errorf("%s: skills off = %v, matching model = %q", name, cfg.SkillsDisabled, cfg.OllamaEmbeddingModel)
		}
	}
}

func mustLoad(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.LoadWithoutHooks()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// The listen, say and voices commands run on Nora's settings, not obey-voice's.
func TestTestCommandsUseNorasSettings(t *testing.T) {
	config.SetProductForTest(t, Nora())
	config.SetConfigDirForTest(t, t.TempDir())
	cfg := devcmd.Config("Zoey")
	if cfg.AgentName != "Nora" || !cfg.NameSummonEnabled || cfg.OpenAISpeechBackend != "cpu" {
		t.Errorf("agent=%q summon=%v backend=%q", cfg.AgentName, cfg.NameSummonEnabled, cfg.OpenAISpeechBackend)
	}
}

func TestNoraShipsTheWeatherTool(t *testing.T) {
	tools := Nora().Tools
	if len(tools) != 1 || tools[0].Name != "weather" || tools[0].Run == nil {
		t.Fatalf("Nora's tools: %+v", tools)
	}
}
