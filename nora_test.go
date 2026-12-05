package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/audio"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/kws"
)

// The product record is what makes the application Nora. These are the
// choices made for the user, so a change to any of them should be deliberate.
func TestNoraIsOneAssistantAlreadyConfigured(t *testing.T) {
	product := nora()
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
		"skills_enabled": true, "ollama_embedding_model": "", "ollama_model": replyModels[0],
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

// The real thing, built and run from a fresh home directory: what Nora shows,
// where it keeps its files, the one persona it has, and what the model is
// told in a conversation. No microphone, speech models or Ollama.
func TestNoraFromAFreshInstall(t *testing.T) {
	if testing.Short() {
		t.Skip("builds nora")
	}
	binary := filepath.Join(t.TempDir(), "nora")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	home, tmp := t.TempDir(), t.TempDir()
	env := []string{"HOME=" + home, "TMPDIR=" + tmp, "PATH=" + os.Getenv("PATH"), "NO_COLOR=1"}
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir, cmd.Env = home, env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("nora %v: %v\n%s", args, err, out)
		}
		return string(out)
	}

	// Her tools start in a folder of her own, made the first time, and not
	// wherever the login service happens to start her.
	if got := run("config", "get", "work_dir"); !strings.Contains(got, "~/nora") {
		t.Errorf("work_dir:\n%s", got)
	}

	help := run("--help")
	if !strings.Contains(help, "Nora — a voice assistant that answers to its name") || !strings.Contains(help, "nora [command]") {
		t.Errorf("--help:\n%.400s", help)
	}
	for _, gone := range []string{"audiobook", "meeting", "serve", "narrate", "library", "benchmark"} {
		if strings.Contains(help, "\n    "+gone+" ") {
			t.Errorf("--help still lists obey-voice's %s", gone)
		}
	}
	for _, kept := range []string{"continue", "config", "models", "doctor"} {
		if !strings.Contains(help, "\n    "+kept+" ") {
			t.Errorf("--help does not list %s", kept)
		}
	}
	personas := run("persona", "list")
	if !strings.Contains(personas, "Nora (nora)") || !strings.Contains(personas, "Zoey") {
		t.Errorf("personas:\n%s", personas)
	}
	for _, theirs := range []string{"Obey (obey)", "Samantha", "Jarvis", "Veronica", "Dylan", "Santa"} {
		if strings.Contains(personas, theirs) {
			t.Errorf("Nora offers obey-voice's %s", theirs)
		}
	}
	paths := run("paths", "--json")
	if !strings.Contains(paths, filepath.Join(home, ".obey", "agents", "voice", "nora")) || !strings.Contains(paths, filepath.Join(home, ".cache", "obey-voice", "models")) {
		t.Errorf("paths:\n%s", paths)
	}
	voices := run("voices")
	if !strings.Contains(voices, "Zoey (default)") || !strings.Contains(voices, "Annika") {
		t.Errorf("voices:\n%s", voices)
	}

	var mu sync.Mutex
	var systems []string
	var tools []string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/chat":
			var request struct {
				Messages []struct{ Role, Content string }
				Tools    []struct{ Function struct{ Name string } }
			}
			_ = json.Unmarshal(body, &request)
			mu.Lock()
			tools = tools[:0]
			for _, tool := range request.Tools {
				tools = append(tools, tool.Function.Name)
			}
			for _, m := range request.Messages {
				if m.Role == "system" {
					systems = append(systems, m.Content)
				}
			}
			mu.Unlock()
			_, _ = io.WriteString(w, `{"model":"stand-in","message":{"role":"assistant","content":"Half past nine."},"done":false}`+"\n"+
				`{"model":"stand-in","message":{"role":"assistant","content":""},"done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":4}`+"\n")
		case "/api/show":
			_, _ = io.WriteString(w, `{"capabilities":["completion","tools"],"model_info":{"general.architecture":"test","test.context_length":8192},"details":{"family":"test"}}`)
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[{"name":"stand-in","model":"stand-in"}]}`)
		case "/api/embed":
			t.Error("Nora asked Ollama to embed a skills catalog")
			_, _ = io.WriteString(w, `{}`)
		default:
			_, _ = io.WriteString(w, `{"models":[]}`)
		}
	}))
	defer model.Close()
	talk := exec.Command(binary, "--text", "--no-voice")
	talk.Dir = home
	// A skill someone added: one folder with a SKILL.md under her own
	// config directory, and she is told it is there.
	lights := filepath.Join(home, ".obey", "agents", "voice", "nora", "skills", "lights")
	if err := os.MkdirAll(lights, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lights, "SKILL.md"), []byte("---\nname: lights\ndescription: Turn the living-room lights on or off with the lights script.\n---\n\nRun `lights on` or `lights off`.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A tool someone added: one YAML file under her own config directory.
	toolsDir := filepath.Join(home, ".obey", "agents", "voice", "nora", "tools")
	if err := os.MkdirAll(toolsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(toolsDir, "lights.yaml"), []byte("name: lights\ndescription: Turn the living-room lights on or off.\narguments:\n  state:\n    type: string\n    enum: [on, off]\n    required: true\nrun: [echo, lights, \"{state}\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	talk.Env = append(slices.Clone(env), "OLLAMA_HOST="+model.URL, "OLLAMA_MODEL=stand-in")
	talk.Stdin = strings.NewReader("What time is it?\n")
	said, err := talk.CombinedOutput()
	if err != nil {
		t.Fatalf("a typed conversation: %v\n%s", err, said)
	}
	if !strings.Contains(string(said), "Nora: Half past nine.") {
		t.Errorf("the reply was not Nora's:\n%s", said)
	}
	mu.Lock()
	told := strings.Join(systems, "\n")
	offered := slices.Clone(tools)
	mu.Unlock()
	if !strings.Contains(told, "You are Nora, a voice assistant") {
		t.Errorf("the model was not told it is Nora:\n%.400s", told)
	}
	for _, theirs := range []string{"Obey Voice", "You are Obey", "Samantha"} {
		if at := strings.Index(told, theirs); at >= 0 {
			t.Errorf("the model was told about %s: ...%s...", theirs, told[max(0, at-100):min(len(told), at+140)])
		}
	}
	if !strings.Contains(told, "Turn the living-room lights on or off") {
		t.Errorf("the model was not told about the skill in her skills folder:\n%.600s", told)
	}
	// The model is offered the tool she ships with and the one in her tools
	// folder, after obey-voice's own, in an order that does not change.
	if at := slices.Index(offered, "weather"); at <= slices.Index(offered, "run_command") || at+1 >= len(offered) || offered[at+1] != "lights" {
		t.Errorf("tools offered to the model: %v", offered)
	}
	listed := run("tools")
	for _, want := range []string{"weather", "lights", "lights.yaml"} {
		if !strings.Contains(listed, want) {
			t.Errorf("`nora tools` does not show %s:\n%s", want, listed)
		}
	}
	if tried := run("tools", "run", "lights", "state=on"); !strings.Contains(tried, "lights on") {
		t.Errorf("`nora tools run lights state=on`:\n%s", tried)
	}
	// Having started once, she has her folder.
	if info, err := os.Stat(filepath.Join(home, "nora")); err != nil || !info.IsDir() {
		t.Errorf("her folder was not made the first time she started: %v", err)
	}

	// The settings as the application loads them, not as `config get` prints
	// them: the loader once turned Nora's echo cancellation off behind a
	// default that still read "nlms", and name summon was then refused.
	// doctor exits non-zero on a fresh install, where no model is downloaded
	// yet; what matters here is what it says about name summon.
	check := exec.Command(binary, "doctor")
	check.Dir, check.Env = home, env
	out, _ := check.CombinedOutput()
	doctor := string(out)
	if !strings.Contains(doctor, "stt-provider") {
		t.Fatalf("doctor did not run:\n%s", doctor)
	}
	if strings.Contains(doctor, "name-summon") && !strings.Contains(doctor, "[OK  ] name-summon") {
		t.Errorf("doctor reports name summon cannot run:\n%s", doctor)
	}
	if strings.Contains(doctor, "voice front end is off") || strings.Contains(doctor, "voice_frontend=off") {
		t.Errorf("echo cancellation is off as loaded:\n%s", doctor)
	}

	// Nothing of Nora's lands in obey-voice's directories, except the models
	// folder every product shares.
	shared := filepath.Join(home, ".cache", "obey-voice")
	for _, dir := range []string{home, tmp} {
		_ = filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
			if path == shared || strings.HasPrefix(path, filepath.Join(shared, "models")) {
				return nil
			}
			if err == nil && strings.Contains(strings.TrimPrefix(path, dir), "obey-voice") {
				t.Errorf("Nora wrote into something named for obey-voice: %s", path)
			}
			return nil
		})
	}
}

// The voice decides the pack: nobody should have to know that Annika is in a
// different download from Harper.
func TestVoiceChoosesItsPack(t *testing.T) {
	if len(englishVoices) != 37 {
		t.Fatalf("%d English voices, the English pack has 37", len(englishVoices))
	}
	config.SetProductForTest(t, nora())
	config.SetConfigDirForTest(t, t.TempDir())
	for voice, multilingual := range map[string]bool{
		"Harper": false, "harper": false, " Zoey ": false, "Fennick the Young Elf": false, "default": false, "": false,
		"Annika": true, "annika": true, "Lucía-Sol": true, "a voice nobody has heard of": true,
	} {
		cfg := toolConfig(toolSettings{voice: voice})
		if cfg.OpenAISpeechMultilingual != multilingual || cfg.OpenAISpeechVoice != voice || !config.OpenAISpeechSelected(cfg) {
			t.Errorf("voice %q: multilingual=%v voice=%q provider=%q", voice, cfg.OpenAISpeechMultilingual, cfg.OpenAISpeechVoice, cfg.TTSProvider)
		}
	}
	// The test commands run on Nora's settings, not obey-voice's.
	cfg := toolConfig(toolSettings{voice: defaultVoice, device: "Headset", speechDevice: "vulkan"})
	if cfg.AgentName != "Nora" || !cfg.NameSummonEnabled || cfg.InputDevice != "Headset" || cfg.OpenAISpeechBackend != "vulkan" {
		t.Errorf("agent=%q summon=%v device=%q backend=%q", cfg.AgentName, cfg.NameSummonEnabled, cfg.InputDevice, cfg.OpenAISpeechBackend)
	}
	if got := toolConfig(toolSettings{voice: defaultVoice}).OpenAISpeechBackend; got != "cpu" {
		t.Errorf("voice server device with no flag = %q, want Nora's default", got)
	}
	var listed bytes.Buffer
	printVoices(&listed)
	if !strings.Contains(listed.String(), "Zoey (default)") || !strings.Contains(listed.String(), "Annika") || !strings.Contains(listed.String(), "noncommercial") {
		t.Errorf("voices listing:\n%s", listed.String())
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
