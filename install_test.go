package main

import (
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
)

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
