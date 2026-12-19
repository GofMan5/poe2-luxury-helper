// Command poe2overlay runs the POE2 Luxury Helper desktop overlay.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/gofman5/poe2-luxury-helper/internal/app"
	"github.com/gofman5/poe2-luxury-helper/internal/obs"
	"github.com/gofman5/poe2-luxury-helper/internal/version"
)

func main() {
	runtime.LockOSThread()

	cfgPath := flag.String("config", "configs/config.toml", "path to TOML configuration file")
	pprofAddr := flag.String("pprof", "", "optional loopback address for dev pprof (e.g. 127.0.0.1:6060)")
	showVer := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVer {
		fmt.Printf("poe2-luxury-helper %s (%s)\n", version.Version, version.Commit)
		return
	}

	cfg, err := app.LoadConfig(*cfgPath)
	if err != nil {
		logger := obs.NewLogger("error")
		logger.Error("failed to load config", "err", err)
		os.Exit(1)
	}
	if *pprofAddr != "" {
		cfg.Overlay.PprofAddr = *pprofAddr
	}

	logger := obs.NewLogger(cfg.General.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("failed to initialize app", "err", err)
		os.Exit(1)
	}

	if err := application.Run(ctx); err != nil {
		logger.Error("application exited with error", "err", err)
		os.Exit(1)
	}
}
