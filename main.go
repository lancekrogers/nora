// Command nora is a voice assistant you talk to by name. It is the obey-voice
// application running as its own product: one persona, already configured,
// opening straight into the conversation.
//
//	nora           talk to it: "Nora, ..."
//	nora listen    the wake word alone: print each time the name is heard
//	nora say TEXT  speak a line in its voice, with no microphone or model
//	nora voices    list the voices it can speak with
//
// Everything else (nora config, nora models, nora doctor, nora --help) is
// obey-voice's own command of that name, acting on Nora's settings.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceagent/config"
	"github.com/Obedience-Corp/obey-voice/pkg/voiceapp"

	"github.com/lancekrogers/nora/internal/devcmd"
	"github.com/lancekrogers/nora/internal/product"
)

func main() {
	nora := product.Nora()
	args := os.Args[1:]
	// Nora's own test commands. They use the engine directly, with no
	// application around it, so they set the product themselves: that is what
	// puts them on Nora's settings and models and not obey-voice's.
	if len(args) > 0 && devcmd.Is(args[0]) {
		if err := config.SetProduct(nora); err != nil {
			fmt.Fprintln(os.Stderr, "nora:", err)
			os.Exit(1)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := devcmd.Run(ctx, args[0], args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "nora:", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(voiceapp.Run(nora))
}
