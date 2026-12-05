package devcmd

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/audio"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/kws"
)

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
