package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/audio"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/brain"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/events"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/kws"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/prompts"
)

// hostile is an obey-voice install set up the opposite way to what Nora
// needs, as the one on the development machine is.
func hostile() *config.Config {
	return &config.Config{
		AgentName: "Samantha", ActivePersona: "samantha", Persona: "samantha",
		VoiceFrontend: config.VoiceFrontendOff, TTSProvider: "openai-speech", TTSVoice: "someone-elses-voice", TTSFallbackProvider: "disabled",
		STTProvider: "whisper", SkillsEnabled: true, OllamaEmbeddingModel: "nomic-embed-text", VoiceToolsEnabled: true, VoiceWorkEnabled: true, GroupParticipationEnabled: true,
		OllamaHost: "http://example.invalid:11434", OllamaModel: "house-model", ModelsDir: "/models", InputDevice: "Desk Mic",
	}
}

func TestNoraConfigSetsWhatNameSummonNeeds(t *testing.T) {
	base := hostile()
	cfg, err := noraConfig(base, defaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentName != "Nora" || cfg.Persona != "nora" || cfg.ActivePersona != "" {
		t.Errorf("identity: agent=%q persona=%q active=%q", cfg.AgentName, cfg.Persona, cfg.ActivePersona)
	}
	if !cfg.NameSummonEnabled || !cfg.AcousticNameEnabled || len(cfg.NameSummonAliases) != 1 {
		t.Errorf("summon=%v acoustic=%v aliases=%q", cfg.NameSummonEnabled, cfg.AcousticNameEnabled, cfg.NameSummonAliases)
	}
	if config.NameSummonSelfTriggerRisk(cfg) || !cfg.BargeInEnabled {
		t.Errorf("front end %q, barge-in %v: Nora would hear itself or could not be stopped", cfg.VoiceFrontend, cfg.BargeInEnabled)
	}
	if err := config.ValidateAcousticName(cfg); err != nil {
		t.Errorf("the keyword model would not be installed: %v", err)
	}
	if !config.OpenAISpeechSelected(cfg) || cfg.TTSFallbackProvider != "disabled" || cfg.BrainProvider != "ollama" {
		t.Errorf("tts=%q fallback=%q brain=%q", cfg.TTSProvider, cfg.TTSFallbackProvider, cfg.BrainProvider)
	}
	// The default voice has to work on a machine with no account anywhere.
	if cfg.OpenAISpeechVoice != "Harper" || cfg.OpenAISpeechMultilingual {
		t.Errorf("voice=%q multilingual=%v: the default must come from the English pack", cfg.OpenAISpeechVoice, cfg.OpenAISpeechMultilingual)
	}
	// The wake window lets the room reach the model. It must not reach tools.
	if cfg.VoiceToolsEnabled || cfg.VoiceWorkEnabled || cfg.GroupParticipationEnabled || brain.ToolSurfaceContext(cfg) != "" {
		t.Errorf("tools=%v work=%v group=%v surface=%q", cfg.VoiceToolsEnabled, cfg.VoiceWorkEnabled, cfg.GroupParticipationEnabled, brain.ToolSurfaceContext(cfg))
	}
	if cfg.SkillsEnabled || cfg.OllamaEmbeddingModel != "" {
		t.Errorf("skills=%v embedding=%q: the machine's skills would reach Nora's requests", cfg.SkillsEnabled, cfg.OllamaEmbeddingModel)
	}
	// Where things are is the machine's business.
	if cfg.OllamaHost != base.OllamaHost || cfg.OllamaModel != "house-model" || cfg.ModelsDir != "/models" || cfg.InputDevice != "Desk Mic" {
		t.Errorf("host=%q model=%q models=%q device=%q", cfg.OllamaHost, cfg.OllamaModel, cfg.ModelsDir, cfg.InputDevice)
	}
	if base.AgentName != "Samantha" || !base.VoiceToolsEnabled {
		t.Error("the caller's config was changed")
	}
}

func TestNoraConfigTakesTheCommandLine(t *testing.T) {
	s := defaultSettings()
	s.name, s.aliases, s.model, s.voice, s.device = "Juno", nil, "small", "Zoey", "Headset"
	cfg, err := noraConfig(hostile(), s)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentName != "Juno" || len(cfg.NameSummonAliases) != 0 || cfg.OllamaModel != "small" || cfg.OpenAISpeechVoice != "Zoey" || cfg.OpenAISpeechMultilingual || cfg.InputDevice != "Headset" {
		t.Errorf("%q %q %q %q %q", cfg.AgentName, cfg.NameSummonAliases, cfg.OllamaModel, cfg.OpenAISpeechVoice, cfg.InputDevice)
	}
	base := hostile()
	base.OllamaModel = ""
	if _, err := noraConfig(base, defaultSettings()); err == nil || !strings.Contains(err.Error(), "-model") {
		t.Errorf("no model anywhere: err = %v", err)
	}
}

func TestNoraOptionsCarryTheWindows(t *testing.T) {
	s := defaultSettings()
	opts := noraOptions(&config.Config{}, s, "/p")
	if !opts.NameSummonLive || opts.NameSummonWake != 8*time.Second || opts.NameSummonFollowUp != 10*time.Second || opts.PromptsDir != "/p" || opts.ExternalAddressing {
		t.Errorf("%+v", opts)
	}
	s.wake = 0
	if opts := noraOptions(&config.Config{}, s, ""); !opts.NameSummonLive || opts.NameSummonWake != 0 {
		t.Errorf("-wake 0 must keep the cue and drop the window: %+v", opts)
	}
}

func TestPromptIsNorasAndResolves(t *testing.T) {
	dir, err := writePromptsTo(filepath.Join(t.TempDir(), "prompts"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := prompts.Resolver{UserDir: dir}.Resolve(prompts.KindPersona, "nora")
	if err != nil {
		t.Fatalf("obey-voice cannot read Nora's persona: %v", err)
	}
	text := doc.Assemble()
	if !strings.Contains(text, "{agent_name}") || strings.Contains(text, "Samantha") || !strings.Contains(text, "no tools") {
		t.Errorf("persona text:\n%s", text)
	}
}

// fakeOllama answers enough of the Ollama API for one reply and keeps every
// chat request it was sent.
type fakeOllama struct {
	mu    sync.Mutex
	chats []map[string]any
	paths []string
}

func (f *fakeOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.Path)
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/chat":
		var request map[string]any
		_ = json.Unmarshal(body, &request)
		f.mu.Lock()
		f.chats = append(f.chats, request)
		f.mu.Unlock()
		_, _ = io.WriteString(w, `{"model":"house-model","message":{"role":"assistant","content":"Half past nine."},"done":false}`+"\n"+
			`{"model":"house-model","message":{"role":"assistant","content":""},"done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":4}`+"\n")
	case "/api/show":
		_, _ = io.WriteString(w, `{"capabilities":["completion","tools"],"model_info":{"general.architecture":"test","test.context_length":8192},"details":{"family":"test"}}`)
	case "/api/tags":
		_, _ = io.WriteString(w, `{"models":[{"name":"house-model","model":"house-model"}]}`)
	case "/api/ps":
		_, _ = io.WriteString(w, `{"models":[]}`)
	case "/api/version":
		_, _ = io.WriteString(w, `{"version":"0.40.16"}`)
	default:
		_, _ = io.WriteString(w, `{}`)
	}
}

// What the model is actually sent, through the real obey-voice Ollama
// provider: Nora's identity and no tools. Typed input, so no audio is needed.
func TestTheModelIsToldItIsNoraAndGivenNoTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config.SetConfigDirForTest(t, filepath.Join(home, "install")) // nothing may land in a real obey-voice install
	server := &fakeOllama{}
	ollama := httptest.NewServer(server)
	defer ollama.Close()

	base := hostile()
	base.OllamaHost = ollama.URL
	cfg, err := noraConfig(base, defaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	dir, err := writePromptsTo(filepath.Join(home, "prompts"))
	if err != nil {
		t.Fatal(err)
	}
	// The same config and prompts as `nora`, without the microphone: name
	// summon and its listener do not apply to typed text.
	agent, cleanup, err := voiceagent.New(context.Background(), voiceagent.Options{
		Config: cfg, PromptsDir: dir, Events: events.NewBus(), TextOnly: true, Silent: true,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := agent.SendText(ctx, "What time is it?"); err != nil {
		t.Fatalf("SendText: %v", err)
	}

	server.mu.Lock()
	defer server.mu.Unlock()
	if len(server.chats) == 0 {
		t.Fatalf("the model was never asked; requests: %v", server.paths)
	}
	for i, chat := range server.chats {
		raw, _ := json.Marshal(chat)
		if tools, ok := chat["tools"].([]any); ok && len(tools) > 0 {
			t.Errorf("request %d offers %d tools", i, len(tools))
		}
		if bytes.Contains(raw, []byte("Samantha")) || bytes.Contains(raw, []byte("run_command")) {
			t.Errorf("request %d mentions Samantha or a shell tool:\n%s", i, raw)
		}
	}
	for _, path := range server.paths {
		if path == "/api/embed" {
			t.Error("Nora asked Ollama to embed a skills catalog")
		}
	}
	first, _ := json.Marshal(server.chats[len(server.chats)-1]["messages"])
	if !bytes.Contains(first, []byte("You are Nora")) {
		t.Errorf("the system prompt does not say who it is:\n%s", first)
	}
}

// scriptedNames hears the name in every frame that starts with 0.5.
type scriptedNames struct{ resets int }

func (s *scriptedNames) Write(samples []float32) ([]kws.Hit, error) {
	if len(samples) > 0 && samples[0] == 0.5 {
		return []kws.Hit{{Name: "Nora", By: 1500 * time.Millisecond}}, nil
	}
	return nil, nil
}
func (s *scriptedNames) Reset() { s.resets++ }

func TestListenCountsHitsAndReportsTheMicrophone(t *testing.T) {
	second := func(first float32) audio.Frame {
		samples := make([]float32, audio.SampleRate)
		samples[0] = first
		return audio.Frame{Samples: samples}
	}
	frames := make(chan audio.Frame, 16)
	for _, first := range []float32{0, 0.5, 0, 0, 0, 0.5} {
		frames <- second(first)
	}
	lost := second(0)
	lost.CaptureGap.SubscriptionDroppedSamples = 8000
	frames <- lost
	reopened := second(0)
	reopened.CaptureSpans = []audio.CaptureSpan{{SampleCount: audio.SampleRate, DeviceDiscontinuity: true}}
	frames <- reopened
	close(frames)

	var out bytes.Buffer
	names := &scriptedNames{}
	at := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	report := listenFrames(context.Background(), &out, frames, names, true, func() time.Time { return at })
	if report.Hits != 2 || report.Audio != 8*time.Second || report.Dropped != 8000 || report.Silent || names.resets != 2 {
		t.Errorf("report %+v, resets %d", report, names.resets)
	}
	printed := out.String()
	if strings.Count(printed, `heard "Nora"`) != 2 || !strings.Contains(printed, "\a") || !strings.Contains(printed, "input level -6 dBFS") {
		t.Errorf("output:\n%q", printed)
	}

	// A microphone that delivers zeros is reported as such, not as "no hits".
	quiet := make(chan audio.Frame, 8)
	for range 6 {
		quiet <- audio.Frame{Samples: make([]float32, audio.SampleRate)}
	}
	close(quiet)
	out.Reset()
	report = listenFrames(context.Background(), &out, quiet, names, false, time.Now)
	if !report.Silent || report.Hits != 0 || !strings.Contains(out.String(), "input level silent") {
		t.Errorf("report %+v, output %q", report, out.String())
	}
	// A run too short to print a level must still not call a live microphone silent.
	short := make(chan audio.Frame, 1)
	short <- second(0.5)
	close(short)
	if report = listenFrames(context.Background(), io.Discard, short, names, false, time.Now); report.Silent {
		t.Error("a two-second run with sound in it was reported silent")
	}
}

func TestRunRejectsWhatItCannotDo(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config.SetConfigDirForTest(t, filepath.Join(home, "install"))
	var listed bytes.Buffer
	printVoices(&listed)
	if !strings.Contains(listed.String(), "Harper (default)") || !strings.Contains(listed.String(), "Annika") || !strings.Contains(listed.String(), "noncommercial") {
		t.Errorf("voices listing:\n%s", listed.String())
	}
	if err := run(context.Background(), []string{"sing"}); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("unknown command: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(home, "install")); len(entries) != 0 {
		t.Errorf("a refused command wrote %d files into the install", len(entries))
	}
}

// The voice decides the pack: nobody should have to know that Annika is in a
// different download from Harper.
func TestVoiceChoosesItsPack(t *testing.T) {
	if len(englishVoices) != 37 {
		t.Fatalf("%d English voices, the English pack has 37", len(englishVoices))
	}
	for voice, multilingual := range map[string]bool{
		"Harper": false, "harper": false, " Zoey ": false, "Fennick the Young Elf": false, "default": false, "": false,
		"Annika": true, "annika": true, "Lucía-Sol": true, "a voice nobody has heard of": true,
	} {
		s := defaultSettings()
		s.voice = voice
		cfg, err := noraConfig(hostile(), s)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.OpenAISpeechMultilingual != multilingual {
			t.Errorf("voice %q: multilingual pack = %v, want %v", voice, cfg.OpenAISpeechMultilingual, multilingual)
		}
	}
}
