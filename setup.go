package main

import (
	"context"
	"fmt"
	"io"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// speechAssets is what Nora needs besides the Ollama reply model: voice
// detection, the recogniser, the keyword model and the Phonon voice.
var speechAssets = config.AssetRequest{NeedVAD: true, NeedSTT: true, NeedTTS: true}

// missingAssets names what is not installed in the models directory.
func missingAssets(cfg *config.Config) ([]string, error) {
	manifest, err := config.ManifestFor(cfg, speechAssets)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, status := range manifest.Status(config.ModelsDirFrom(cfg)) {
		if !status.Installed {
			missing = append(missing, status.Name)
		}
	}
	return missing, nil
}

func setup(ctx context.Context, out io.Writer, cfg *config.Config) error {
	fmt.Fprintf(out, "Models go in %s (shared with obey-voice).\n", config.ModelsDirFrom(cfg))
	last := ""
	progress := func(name string, pct float64) {
		// Every ten percent: a line per percent buries the one that matters.
		line := fmt.Sprintf("  %s %3.0f%%", name, pct-float64(int(pct)%10))
		if line != last {
			fmt.Fprintln(out, line)
			last = line
		}
	}
	// Hearing first, then the voice, so that a voice download that fails
	// still leaves `nora listen` usable.
	if err := config.EnsureRuntimeAssets(ctx, cfg, config.AssetRequest{NeedVAD: true, NeedSTT: true}, progress); err != nil {
		return err
	}
	fmt.Fprintln(out, "Hearing is installed: `nora listen` will work.")
	if err := config.EnsureRuntimeAssets(ctx, cfg, speechAssets, progress); err != nil {
		return fmt.Errorf("the voice is not installed, so `nora` cannot talk yet: %w", err)
	}
	missing, err := missingAssets(cfg)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("still missing after setup: %v", missing)
	}
	fmt.Fprintln(out, "Speech models are installed.")
	return nil
}
