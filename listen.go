package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/audio"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/kws"
)

type listenOptions struct {
	modelDir string
	names    []string
	device   string
	bell     bool
	// frontend is the microphone processing talk mode uses, so both modes
	// give the keyword model the same kind of audio.
	frontend *config.Config
}

// listenFrontend is the part of Nora's settings that shapes microphone audio.
func listenFrontend(base *config.Config, frontend string) *config.Config {
	cfg := base.Clone()
	cfg.VoiceFrontend = frontend
	return cfg
}

// nameWriter is the part of kws.Listener that listen uses.
type nameWriter interface {
	Write(samples []float32) ([]kws.Hit, error)
	Reset()
}

// listenReport is what a listen run adds up to.
type listenReport struct {
	Audio   time.Duration
	Hits    int
	Dropped uint64
	// Silent is true when the microphone delivered nothing but zeros, which
	// is what macOS hands a program without microphone permission.
	Silent bool
}

// listen runs the microphone and the keyword model alone: no recognition, no
// model, no speech. It is the tool for counting how often the name is heard,
// and how often something else is taken for it, on a given machine.
func listen(ctx context.Context, out io.Writer, opts listenOptions) error {
	var names []string
	for _, name := range opts.names {
		if err := kws.CheckName(name); err != nil {
			fmt.Fprintf(out, "Not listening for %q: %v\n", name, err)
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return fmt.Errorf("the keyword model cannot spell any of %q", opts.names)
	}
	listener, err := kws.NewListener(opts.modelDir, names)
	if err != nil {
		return fmt.Errorf("%w (run `nora setup`)", err)
	}
	defer listener.Close()

	capture := audio.NewCaptureWithDevice(opts.device)
	if opts.frontend != nil {
		frontend, err := voiceagent.NewVoiceFrontend(opts.frontend)
		if err != nil {
			return fmt.Errorf("microphone processing: %w", err)
		}
		if frontend != nil {
			defer frontend.Close()
			capture.SetFrontend(frontend)
		}
	}
	if err := capture.Start(ctx); err != nil {
		return fmt.Errorf("open the microphone: %w", err)
	}
	defer capture.Stop()
	id, frames := capture.SubscribeFrames(512)
	defer capture.Unsubscribe(id)

	processing := "none"
	if opts.frontend != nil {
		processing = opts.frontend.VoiceFrontend
	}
	fmt.Fprintf(out, "Listening for %q (microphone processing: %s). Ctrl-C to stop.\n", listener.Names(), processing)
	report := listenFrames(ctx, out, frames, listener, opts.bell, time.Now)
	fmt.Fprintf(out, "\nHeard the name %d times in %s of audio.\n", report.Hits, report.Audio.Round(time.Second))
	if report.Dropped > 0 {
		fmt.Fprintf(out, "Lost %.1f s of audio: the machine was too busy to keep up.\n", float64(report.Dropped)/audio.SampleRate)
	}
	if report.Silent && report.Audio > 0 {
		fmt.Fprintln(out, "The microphone gave only silence. On macOS, allow this terminal under Privacy & Security > Microphone, and run it at the machine rather than over SSH.")
	}
	return nil
}

// levelEvery is how often the input level is printed, so a dead or muted
// microphone shows up before anyone wonders why the name is never heard.
const levelEvery = 5 * time.Second

func listenFrames(ctx context.Context, out io.Writer, frames <-chan audio.Frame, listener nameWriter, bell bool, now func() time.Time) listenReport {
	report := listenReport{Silent: true}
	var samples int64
	var peak float32
	var sinceLevel int64
	for {
		select {
		case <-ctx.Done():
			report.Audio = time.Duration(samples) * time.Second / audio.SampleRate
			return report
		case frame, ok := <-frames:
			if !ok {
				report.Audio = time.Duration(samples) * time.Second / audio.SampleRate
				return report
			}
			report.Dropped += frame.CaptureGap.SubscriptionDroppedSamples
			if lostAudio(frame) {
				// The audio either side of a hole is not one sound.
				listener.Reset()
			}
			for _, x := range frame.Samples {
				if x < 0 {
					x = -x
				}
				if x > peak {
					peak = x
				}
			}
			if peak > 0 {
				report.Silent = false
			}
			samples += int64(len(frame.Samples))
			sinceLevel += int64(len(frame.Samples))
			hits, err := listener.Write(frame.Samples)
			if err != nil {
				fmt.Fprintf(out, "The keyword model stopped: %v\n", err)
				report.Audio = time.Duration(samples) * time.Second / audio.SampleRate
				return report
			}
			for _, hit := range hits {
				report.Hits++
				mark := ""
				if bell {
					mark = "\a"
				}
				fmt.Fprintf(out, "%s  heard %q  (%d so far, %s in)%s\n", clock(now()), hit.Name, report.Hits, hit.By.Round(100*time.Millisecond), mark)
			}
			if sinceLevel >= int64(levelEvery.Seconds()*audio.SampleRate) {
				fmt.Fprintf(out, "%s  input level %s\n", clock(now()), level(peak))
				peak, sinceLevel = 0, 0
			}
		}
	}
}

// lostAudio reports whether frame does not follow on from the one before:
// callbacks dropped because the machine was busy, or a microphone that was
// reopened or changed.
func lostAudio(frame audio.Frame) bool {
	gap := frame.CaptureGap
	if gap.SubscriptionDroppedSamples > 0 || gap.SubscriptionDeviceDiscontinuity || gap.DeviceDiscontinuity {
		return true
	}
	for _, span := range frame.CaptureSpans {
		if span.DeviceDiscontinuity {
			return true
		}
	}
	return false
}

// level names the loudest sample of the last few seconds in decibels below
// full scale, the way a recording meter does.
func level(peak float32) string {
	if peak <= 0 {
		return "silent"
	}
	return fmt.Sprintf("%.0f dBFS", 20*math.Log10(float64(peak)))
}
