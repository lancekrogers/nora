package devcmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// The voice decides the pack: nobody should have to know that Annika is in a
// different download from Harper.
func TestVoiceChoosesItsPack(t *testing.T) {
	if len(englishVoices) != 37 {
		t.Fatalf("%d English voices, the English pack has 37", len(englishVoices))
	}
	config.SetProductForTest(t, testProduct())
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
	// A flag wins over the product's setting.
	cfg := toolConfig(toolSettings{voice: defaultVoice, device: "Headset", speechDevice: "vulkan"})
	if cfg.InputDevice != "Headset" || cfg.OpenAISpeechBackend != "vulkan" {
		t.Errorf("device=%q backend=%q", cfg.InputDevice, cfg.OpenAISpeechBackend)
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

// testProduct stands in for the product main sets, with the setting the flags
// override. internal/product checks the commands against Nora's own record.
func testProduct() config.Product {
	return config.Product{
		Name: "Nora", Slug: "nora", Command: "nora",
		Defaults: map[string]any{"openai_speech_backend": "cpu"},
	}
}
