// Package devcmd is Nora's own test commands: listen, say and voices. They use
// the engine directly, so the caller sets the product (config.SetProduct)
// before Run; that is where their settings come from.
package devcmd

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// Is reports whether name is one of the test commands. Everything else is the
// application's.
func Is(name string) bool {
	return name == "listen" || name == "say" || name == "voices"
}

// toolSettings are what the test commands' flags can change.
type toolSettings struct {
	// voice is a Phonon voice name. Which of Phonon's two packs it comes
	// from follows from the name: see needsFullCatalog.
	voice string
	// device is the microphone, by name. Empty is the system's.
	device string
	// speechDevice is where the Phonon voice server runs on Linux: cpu,
	// vulkan or cuda. Empty keeps Nora's default.
	speechDevice string
}

// Run runs the test command name with its arguments.
func Run(ctx context.Context, name string, args []string) error {
	s := toolSettings{voice: defaultVoice}
	flags := flag.NewFlagSet("nora "+name, flag.ContinueOnError)
	flags.StringVar(&s.voice, "voice", s.voice, "Phonon voice name, for example Zoey or Harper")
	flags.StringVar(&s.device, "device", "", "microphone name (default: the system's)")
	flags.StringVar(&s.speechDevice, "speech-device", "", "Linux only: run the voice on cpu, vulkan or cuda (default: cpu)")
	bell := flags.Bool("bell", false, "with listen: ring the terminal bell when the name is heard")
	duration := flags.Duration("for", 0, "with listen: stop after this long (default: until Ctrl-C)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg := toolConfig(s)
	switch name {
	case "voices":
		printVoices(os.Stdout)
		return nil
	case "say":
		text := strings.TrimSpace(strings.Join(flags.Args(), " "))
		if text == "" {
			text = "Hello, I'm " + cfg.AgentName + ". Say my name, then what you want."
		}
		return say(ctx, os.Stdout, cfg, text)
	default: // listen
		if *duration > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, *duration)
			defer cancel()
		}
		return listen(ctx, os.Stdout, listenOptions{
			modelDir: keywordModelDir(cfg), names: append([]string{cfg.AgentName}, cfg.NameSummonAliases...),
			device: s.device, bell: *bell, frontend: cfg,
		})
	}
}

// Config is the settings a test command runs with when no flag but the voice
// is given.
func Config(voice string) *config.Config { return toolConfig(toolSettings{voice: voice}) }

// toolConfig is Nora's settings for the test commands: the product's defaults
// with the user's own config over them, and then the flags. It is read the
// way the application reads it, so a test command and a conversation use the
// same microphone, models and voice.
func toolConfig(s toolSettings) *config.Config {
	cfg, err := config.LoadWithoutHooks()
	if err != nil {
		// A config file that does not load must not stop a microphone test.
		cfg = config.Defaults()
	}
	// The persona's profile is applied by the application, not by this load.
	cfg.TTSProvider = config.OpenAISpeechProviderName
	cfg.OpenAISpeechVoice = s.voice
	cfg.OpenAISpeechMultilingual = needsFullCatalog(s.voice)
	if s.speechDevice != "" {
		cfg.OpenAISpeechBackend = s.speechDevice
	}
	if s.device != "" {
		cfg.InputDevice = s.device
	}
	return cfg
}

// keywordModelDir is where obey-voice installs the keyword model.
func keywordModelDir(cfg *config.Config) string {
	return filepath.Join(config.ModelsDirFrom(cfg), config.AcousticNameModelDir)
}

// clock prints the time of day events are stamped with.
func clock(t time.Time) string { return t.Format("15:04:05.0") }
