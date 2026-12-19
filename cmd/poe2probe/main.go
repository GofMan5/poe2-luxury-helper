// Command poe2probe is a CLI utility to test PoE2 clipboard parsing, map checks,
// stash regex generation, trade2 JSON payloads, and live community API endpoints.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/adapters/economy/poeninja"
	"github.com/gofman5/poe2-luxury-helper/internal/adapters/trade2"
	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/parser"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/query"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/statmatch"
)

func main() {
	mode := flag.String("mode", "parse", "mode: parse | regex | leagues | economy")
	league := flag.String("league", "Standard", "PoE2 league name")
	inputPath := flag.String("file", "", "optional input file (defaults to stdin)")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	switch *mode {
	case "parse":
		raw, err := readInput(*inputPath)
		if err != nil {
			fatal(err)
		}
		item, err := parser.Parse(raw)
		if err != nil {
			fatal(err)
		}
		statmatch.MatchItem(&item, statmatch.DefaultCoreIndex())
		payload, _ := query.Build(item, domain.TradeQueryOptions{
			League:       *league,
			StatusOption: "securable",
		})
		out := map[string]any{
			"item":          item,
			"trade2_query":  json.RawMessage(payload),
			"poe2db_url":    query.WikiURL(item),
			"waystone_eval": nil,
		}
		if item.Class == domain.ClassWaystone {
			out["waystone_eval"] = mapcheck.Evaluate(item, nil, nil)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)

	case "regex":
		fmt.Println(mapcheck.BuildStashRegex(mapcheck.DefaultDangerMods, nil, 0, 0))

	case "leagues":
		client := trade2.NewClient("POE2LuxuryProbe/0.1 (cli)", nil, nil)
		leagues, err := client.FetchLeagues(ctx)
		if err != nil {
			fatal(err)
		}
		fmt.Println(strings.Join(leagues, "\n"))
		fmt.Printf("rate_limits: %+v\n", client.RateLimitStatuses())

	case "economy":
		ninja := poeninja.NewClient("POE2LuxuryProbe/0.1 (cli)")
		snap, err := ninja.FetchSnapshot(ctx, *league)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("league=%s items=%d rates=%+v\n", snap.League, len(snap.Items), snap.Rates)

	default:
		fatal(fmt.Errorf("unknown mode %q (use parse|regex|leagues|economy)", *mode))
	}
}

func readInput(path string) (string, error) {
	if path != "" {
		b, err := os.ReadFile(path) //nolint:gosec // user-supplied CLI input file path
		return string(b), err
	}
	b, err := io.ReadAll(os.Stdin)
	return string(b), err
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
