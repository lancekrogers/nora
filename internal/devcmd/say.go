package devcmd

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/brain"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/events"
)

// say speaks text in Nora's voice and exits. It uses the same speech setup as
// talking, with no microphone and no model, so it answers "does the voice work
// on this machine, and what does it sound like" by itself.
func say(ctx context.Context, out io.Writer, cfg *config.Config, text string) error {
	bus := events.NewBus()
	spoken := make(chan struct{}, 1)
	failed := make(chan string, 1)
	events.Subscribe(bus, func(events.SpeakingComplete) {
		select {
		case spoken <- struct{}{}:
		default:
		}
	})
	events.Subscribe(bus, func(e events.Error) {
		select {
		case failed <- e.Message:
		default:
		}
	})
	fmt.Fprintf(out, "Speaking as %s...\n", voiceLabel(cfg))
	agent, cleanup, err := voiceagent.New(ctx, voiceagent.Options{
		Config: cfg, Events: bus, TextOnly: true, Brain: &parrot{line: text},
		Logf: func(format string, args ...any) { fmt.Fprintf(out, "  "+format+"\n", args...) },
	})
	if err != nil {
		return fmt.Errorf("%w (for a missing voice, run `nora models ensure --tts`)", err)
	}
	defer cleanup()
	started := time.Now()
	if err := agent.SendText(ctx, text); err != nil {
		return err
	}
	// SendText returns when the reply is handed to the speaker; wait for the
	// sound itself to finish before closing the audio device.
	select {
	case <-spoken:
		fmt.Fprintf(out, "Done in %s.\n", time.Since(started).Round(100*time.Millisecond))
		return nil
	case message := <-failed:
		return fmt.Errorf("speech failed: %s", message)
	case <-time.After(60 * time.Second):
		return fmt.Errorf("no sound finished within a minute")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// parrot is a stand-in for the model: its reply is the line it was given.
type parrot struct {
	line  string
	turns []brain.Turn
}

func (p *parrot) ThinkStream(context.Context, string, brain.StreamOptions) (*brain.Stream, error) {
	chunks := make(chan string, 1)
	done := make(chan brain.StreamResult, 1)
	chunks <- p.line
	close(chunks)
	done <- brain.StreamResult{}
	close(done)
	return &brain.Stream{Chunks: chunks, Done: done}, nil
}

func (p *parrot) ThinkFull(context.Context, string, brain.StreamOptions) (string, error) {
	return p.line, nil
}
func (p *parrot) ClearHistory()              { p.turns = nil }
func (p *parrot) History() []brain.Turn      { return p.turns }
func (p *parrot) LoadHistory(t []brain.Turn) { p.turns = t }
