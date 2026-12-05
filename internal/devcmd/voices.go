package devcmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// defaultVoice is Nora's voice: Zoey, from Phonon's English pack.
const defaultVoice = "Zoey"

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
		mark := ""
		if voice == defaultVoice {
			mark = " (default)"
		}
		fmt.Fprintf(out, "  %s%s\n", voice, mark)
	}
	fmt.Fprintln(out, "\nMultilingual pack (65 more voices in German, Spanish, French and Portuguese; noncommercial licence):")
	fmt.Fprintln(out, "  Annika, a German voice, and any other name from Gradium's Phonon catalog.")
	fmt.Fprintln(out, "  On macOS Ollama serves this pack. On Linux it needs access approved at")
	fmt.Fprintln(out, "  https://huggingface.co/gradium/phonon-40m-multilingual and `hf auth login`.")
	fmt.Fprintln(out, "  Using one also needs `nora config set openai_speech_multilingual true`.")
	fmt.Fprintf(out, "\nHear one:  nora say -voice Harper \"Hello there\"\n")
	fmt.Fprintln(out, "Use one:   nora persona edit nora --voice Harper")
}

// voiceLabel names the voice and, when it matters, the pack it comes from.
func voiceLabel(cfg *config.Config) string {
	if cfg.OpenAISpeechMultilingual {
		return cfg.OpenAISpeechVoice + " (multilingual pack, noncommercial licence)"
	}
	return cfg.OpenAISpeechVoice
}
