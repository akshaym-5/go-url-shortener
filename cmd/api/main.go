package main

import (
	"flag"
	"net/http"
	_ "net/http/pprof"

	"github.com/akshaym-5/go-url-shortener/internal/app"
)

var (
	pprofAddr = flag.String("pprof_addr", "", "Address for pprof server")
)

func main() {
	// Parse command-line flags.
	flag.Parse()

	// Initialize the application
	myapp, err := app.Initialize()
	if err != nil {
		panic(err)
	}
	myapp.Log.Info().Msg("Application initialized successfully")

	// Start pprof server in a separate goroutine if address is provided.
	if *pprofAddr != "" {
		go func() {
			myapp.Log.Info().Msgf("Starting pprof server on %s", *pprofAddr)
			if err := http.ListenAndServe(*pprofAddr, nil); err != nil {
				myapp.Log.Error().Err(err).Msgf("pprof server failed to start: %v", err)
				return
			}
		}()
	}

	// Run the main server and log errors if it fails
	if err := myapp.Run(); err != nil {
		myapp.Log.Error().Err(err).Msgf("Failed to start the server: %v", err)
		panic(err)
	}
}
