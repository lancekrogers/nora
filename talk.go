package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/events"
)

// talk is Nora itself: it opens the microphone, answers what is said to it
// by name, and prints what it heard and decided so the gate can be watched.
func talk(ctx context.Context, out io.Writer, cfg *config.Config, s settings, bell, unchecked bool) error {
	missing, err := missingAssets(cfg)
	if err != nil {
		return err
	}
	if len(missing) > 0 && !unchecked {
		return fmt.Errorf("missing or unverified models: %s. Run `nora setup`, or pass -unchecked if you installed them yourself", strings.Join(missing, ", "))
	}
	promptsDir, err := writePrompts()
	if err != nil {
		return fmt.Errorf("write prompts: %w", err)
	}
	opts := noraOptions(cfg, s, promptsDir)
	opts.Events = events.NewBus()
	opts.Stage = func(label string) { fmt.Fprintf(out, "  %s...\n", label) }
	opts.Logf = func(format string, args ...any) { fmt.Fprintf(out, "  "+format+"\n", args...) }
	stopPrinting := printEvents(opts.Events, out, bell)
	defer stopPrinting()

	fmt.Fprintf(out, "Starting %s: model %s, voice %s, echo cancellation %s, wake window %s, follow-up %s.\n",
		cfg.AgentName, cfg.OllamaModel, voiceLabel(cfg), cfg.VoiceFrontend, onOff(s.wake), onOff(s.followUp))
	agent, cleanup, err := voiceagent.New(ctx, opts)
	if err != nil {
		// obey-voice names its own command in some of these errors.
		return fmt.Errorf("%w (for a missing model or voice, `nora setup` is the equivalent of `obey-voice models ensure`)", err)
	}
	defer cleanup()

	fmt.Fprintf(out, "Say %q, then what you want. Ctrl-C to stop.\n", agent.NameSummon().Names())
	for ctx.Err() == nil {
		if _, err := agent.RunTurn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			fmt.Fprintf(out, "%s  error: %v\n", clock(time.Now()), err)
			// A failing turn must not spin: give the cause a moment to pass.
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
		}
	}
	return nil
}

// voiceLabel names the voice and, when it matters, the pack it comes from.
func voiceLabel(cfg *config.Config) string {
	if cfg.OpenAISpeechMultilingual {
		return cfg.OpenAISpeechVoice + " (multilingual pack, noncommercial licence)"
	}
	return cfg.OpenAISpeechVoice
}

func onOff(d time.Duration) string {
	if d <= 0 {
		return "off"
	}
	return d.String()
}

// printEvents writes one line per thing worth seeing while testing: the name
// heard, what was transcribed, what the gate decided, and the reply.
func printEvents(bus *events.Bus, out io.Writer, bell bool) (stop func()) {
	var mu sync.Mutex
	line := func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(out, clock(time.Now())+"  "+format+"\n", args...)
	}
	return bus.SubscribeAll(func(e events.Event) {
		switch e := e.(type) {
		case events.NameHeard:
			mark := ""
			if bell {
				mark = "\a"
			}
			line("* name heard (%s)%s", e.Name, mark)
		case events.UserInput:
			line("heard: %s", e.Text)
		case events.Info:
			// The gate reports what it ignored, and why, as an Info.
			line("note: %s", e.Message)
		case events.ResponseReady:
			if text := strings.TrimSpace(e.Response); text != "" {
				line("nora: %s", text)
			}
		case events.Error:
			line("error (%s): %s", e.Stage, e.Message)
		}
	})
}
