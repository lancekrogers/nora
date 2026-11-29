package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// Nora's own test commands. Everything else is the application's.
func isTool(name string) bool {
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

func runTool(ctx context.Context, name string, args []string) error {
	s := toolSettings{voice: defaultVoice}
	flags := flag.NewFlagSet("nora "+name, flag.ContinueOnError)
	flags.StringVar(&s.voice, "voice", s.voice, "Phonon voice name, for example Annika or Harper")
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

// defaultVoice is Annika, from Phonon's multilingual pack (Lance's choice,
// 2026-11-28; Nora is noncommercial). englishDefaultVoice is the one to fall
// back on where that pack cannot be had: it installs with no account.
const (
	defaultVoice        = "Annika"
	englishDefaultVoice = "Harper"
)

// englishVoices are the 37 voices of Phonon's English pack, as listed in
// Gradium's catalog (gradium/phonon-voices, language "en"). Every other
// voice, such as the German "Annika", is only in the multilingual pack: 102
// voices, licensed CC BY-NC 4.0 for noncommercial use, served by Ollama on
// macOS and needing approved access on Hugging Face on Linux.
var englishVoices = []string{
	"Alfie", "Azgorath", "Bryony", "Captain Silas Blackwater", "Delia", "Easton", "Edwin", "Elodie-Rose",
	"Everly", "Fairy Godmother", "Fennick the Young Elf", "Freya", "Grub the Ogre", "Hadley", "Harper", "Hugh",
	"Imogen", "Juniper", "Lottie", "Maeve", "Master Aldric", "Micah", "Miles", "Morwenna of the Deep",
	"Old Mortlake", "Pippa", "Preston", "Russell", "Sir Bramwell", "Spencer", "Teddy", "The Snow Queen",
	"The Thing Under the Stairs", "Toby", "Trevor", "Vyrmathrax the Ancient", "Zoey",
}

// needsFullCatalog reports whether voice is outside the English pack. Names
// are matched the way the speech server matches them, without regard to case.
// "default" is each pack's own unnamed voice, so it stays on the English one.
func needsFullCatalog(voice string) bool {
	voice = strings.TrimSpace(voice)
	if voice == "" || strings.EqualFold(voice, config.DefaultOpenAISpeechVoice) {
		return false
	}
	for _, english := range englishVoices {
		if strings.EqualFold(voice, english) {
			return false
		}
	}
	return true
}

// printVoices lists what -voice accepts.
func printVoices(out io.Writer) {
	fmt.Fprintln(out, "English pack (installs anywhere, Apache 2.0):")
	for _, voice := range englishVoices {
		fmt.Fprintf(out, "  %s\n", voice)
	}
	fmt.Fprintln(out, "\nMultilingual pack (65 more voices in German, Spanish, French and Portuguese; noncommercial licence):")
	fmt.Fprintf(out, "  %s (default), a German voice, and any other name from Gradium's Phonon catalog.\n", defaultVoice)
	fmt.Fprintln(out, "  On macOS Ollama serves this pack. On Linux it needs access approved at")
	fmt.Fprintln(out, "  https://huggingface.co/gradium/phonon-40m-multilingual and `hf auth login`.")
	fmt.Fprintf(out, "\nHear one:  nora say -voice Zoey \"Hello there\"\n")
	fmt.Fprintf(out, "Use one:   nora persona edit nora, or `nora config set openai_speech_voice %s`\n", englishDefaultVoice)
}

// voiceLabel names the voice and, when it matters, the pack it comes from.
func voiceLabel(cfg *config.Config) string {
	if cfg.OpenAISpeechMultilingual {
		return cfg.OpenAISpeechVoice + " (multilingual pack, noncommercial licence)"
	}
	return cfg.OpenAISpeechVoice
}

// clock prints the time of day events are stamped with.
func clock(t time.Time) string { return t.Format("15:04:05.0") }
