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

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/platform/win32"
	"github.com/gofman5/poe2-luxury-helper/internal/app"
	"github.com/gofman5/poe2-luxury-helper/internal/obs"
	"github.com/gofman5/poe2-luxury-helper/internal/version"
)

func main() {
	os.Exit(run())
}

func run() int {
	runtime.LockOSThread()

	cfgPath := flag.String("config", "", "path to TOML configuration file (defaults to user config dir)")
	pprofAddr := flag.String("pprof", "", "optional loopback address for dev pprof (e.g. 127.0.0.1:6060)")
	showVer := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVer {
		fmt.Printf("poe2-luxury-helper %s (%s)\n", version.Version, version.Commit)
		return 0
	}

	release, ok := win32.AcquireSingleInstance(`Local\POE2LuxuryHelper_SingleInstance`)
	if !ok {
		logger := obs.NewLogger("warn")
		logger.Warn("another poe2overlay instance is already running; exiting")
		return 0
	}
	defer release()

	resolvedCfgPath := *cfgPath
	if resolvedCfgPath == "" {
		if p, err := app.DefaultConfigPath(); err == nil {
			resolvedCfgPath = p
		}
	}

	cfg, err := app.LoadConfig(resolvedCfgPath)
	if err != nil {
		logger := obs.NewLogger("error")
		logger.Error("failed to load config", "err", err)
		return 1
	}
	if *pprofAddr != "" {
		cfg.Overlay.PprofAddr = *pprofAddr
	}

	logger := obs.NewLogger(cfg.General.LogLevel)
	logger.Info("starting poe2-luxury-helper", "version", version.Version, "config", resolvedCfgPath)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("failed to initialize app", "err", err)
		return 1
	}
	application.SetConfigPath(resolvedCfgPath)

	if err := application.Run(ctx); err != nil {
		logger.Error("application exited with error", "err", err)
		return 1
	}
	return 0
}
