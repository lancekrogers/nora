// Command buildutil is Nora's build dashboard: build, test, lint, coverage and
// clean with one summary each, through Obedience Corp's build-util, as
// obey-voice does. The justfile calls it; run it directly with
//
//	go run ./internal/buildutil <build|build-only|test|lint|coverage|clean>
//
// Its "all" command also runs container integration tests, which Nora does
// not have; `just all` runs lint, test and build in turn.
package main

import (
	"os"
	"time"

	buildutil "github.com/Obedience-Corp/build-util"
	"github.com/Obedience-Corp/build-util/ui"
)

func main() {
	buildutil.Run(os.Args[1:], projectConfig())
}

func projectConfig() buildutil.BuildConfig {
	return buildutil.BuildConfig{
		BinaryName:  "nora",
		MainPath:    ".",
		SectionName: "Nora",
		// The rose of Nora's logo and README badges.
		Palette: ui.Palette{Accent: "#fb7185", Border: "#fb7185"},
		// One test builds nora and holds a typed conversation with it.
		TestTimeout: 3 * time.Minute,
		// Nora has no container tests, so clean has no containers to prune.
		SkipDockerCleanup: true,
	}
}
