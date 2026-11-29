// Command nora is a voice assistant you talk to by name, built on obey-voice.
//
//	nora           talk to it: "Nora, ..."
//	nora listen    the wake word alone: print each time the name is heard
//	nora setup     download the models it needs
//	nora say TEXT  speak a line in its voice, with no microphone or model
//	nora voices    list the voices it can speak with
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "nora:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	command := "talk"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}
	s := defaultSettings()
	flags := flag.NewFlagSet("nora "+command, flag.ContinueOnError)
	aliases := strings.Join(s.aliases, ",")
	flags.StringVar(&s.name, "name", s.name, "the name it answers to")
	flags.StringVar(&aliases, "aliases", aliases, "comma-separated other spellings of the name the recogniser produces")
	flags.StringVar(&s.model, "model", "", "Ollama model for replies (default: obey-voice's ollama_model)")
	flags.StringVar(&s.voice, "voice", s.voice, "Phonon voice name, for example Harper or Annika; a voice outside the English pack uses the multilingual one (noncommercial licence)")
	flags.StringVar(&s.device, "device", "", "microphone name (default: the system's)")
	flags.DurationVar(&s.wake, "wake", s.wake, "how long the name alone keeps it listening; 0 means the request must come with the name")
	flags.DurationVar(&s.followUp, "follow-up", s.followUp, "how long after a reply an answer needs no name; 0 turns it off")
	flags.StringVar(&s.speechDevice, "speech-device", "", "Linux only: run the Phonon voice on cpu, vulkan or cuda (default: obey-voice chooses; cuda needs the CUDA toolkit)")
	bell := flags.Bool("bell", false, "ring the terminal bell when the name is heard")
	unchecked := flags.Bool("unchecked", false, "start even when a model was not installed and verified by setup")
	duration := flags.Duration("for", 0, "with listen: stop after this long (default: until Ctrl-C)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	s.aliases = nil
	for _, alias := range strings.Split(aliases, ",") {
		if alias = strings.TrimSpace(alias); alias != "" {
			s.aliases = append(s.aliases, alias)
		}
	}

	base, err := config.LoadWithoutHooks()
	if err != nil {
		return fmt.Errorf("read obey-voice settings: %w", err)
	}
	s.frontend = pickFrontend(base)
	switch command {
	case "listen":
		if *duration > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, *duration)
			defer cancel()
		}
		return listen(ctx, os.Stdout, listenOptions{
			modelDir: keywordModelDir(base), names: append([]string{s.name}, s.aliases...), device: s.device, bell: *bell,
			frontend: listenFrontend(base, s.frontend),
		})
	case "setup":
		if s.model == "" && strings.TrimSpace(base.OllamaModel) == "" {
			s.model = "unset" // setup downloads speech models; the reply model is Ollama's business
		}
		cfg, err := noraConfig(base, s)
		if err != nil {
			return err
		}
		return setup(ctx, os.Stdout, cfg)
	case "voices":
		printVoices(os.Stdout)
		return nil
	case "say":
		text := strings.TrimSpace(strings.Join(flags.Args(), " "))
		if text == "" {
			text = "Hello, I'm " + s.name + ". Say my name, then what you want."
		}
		if s.model == "" && strings.TrimSpace(base.OllamaModel) == "" {
			s.model = "unset" // say uses no reply model
		}
		cfg, err := noraConfig(base, s)
		if err != nil {
			return err
		}
		return say(ctx, os.Stdout, cfg, text)
	case "talk":
		cfg, err := noraConfig(base, s)
		if err != nil {
			return err
		}
		return talk(ctx, os.Stdout, cfg, s, *bell, *unchecked)
	default:
		return fmt.Errorf("unknown command %q: use nora, nora listen, nora say, nora voices or nora setup", command)
	}
}

// clock prints the time of day events are stamped with.
func clock(t time.Time) string { return t.Format("15:04:05.0") }
