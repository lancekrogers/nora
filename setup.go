package main

import (
	"context"
	"fmt"
	"io"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
)

// speechAssets is what Nora needs on disk besides the Ollama model: voice
// detection, the recogniser, the keyword model and the voice.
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
	err := config.EnsureRuntimeAssets(ctx, cfg, speechAssets, func(name string, pct float64) {
		line := fmt.Sprintf("  %s %3.0f%%", name, pct)
		if line != last {
			fmt.Fprintln(out, line)
			last = line
		}
	})
	if err != nil {
		return err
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
