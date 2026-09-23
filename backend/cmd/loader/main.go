package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"israelimru.com/ow-tracker/overfast"
)

var gamemodes = []string{"competitive", "quickplay"}

// snapshot identifies one saved blob on disk.
type snapshot struct {
	path      string
	date      string // YYYY-MM-DD, taken from the parent directory
	battletag string
	gamemode  string
}

// parseName pulls battletag and gamemode out of a filename like
// "IzzyReal-11893-competitive.json". Battletags contain a dash themselves,
// so trim the known gamemode suffix rather than splitting on "-".
func parseName(base string) (battletag, gamemode string, ok bool) {
	name := strings.TrimSuffix(base, ".json")
	for _, gm := range gamemodes {
		if trimmed, found := strings.CutSuffix(name, "-"+gm); found {
			return trimmed, gm, true
		}
	}
	return "", "", false
}

func collect(dataRoot string) ([]snapshot, error) {
	paths, err := filepath.Glob(filepath.Join(dataRoot, "*", "*.json"))
	if err != nil {
		return nil, fmt.Errorf("globbing %s: %w", dataRoot, err)
	}

	var out []snapshot
	for _, p := range paths {
		battletag, gamemode, ok := parseName(filepath.Base(p))
		if !ok {
			// Not a snapshot we recognise (stray file, temp leftover). Skip it
			// rather than failing the whole run.
			fmt.Fprintf(os.Stderr, "skipping unrecognised file: %s\n", p)
			continue
		}
		out = append(out, snapshot{
			path:      p,
			date:      filepath.Base(filepath.Dir(p)),
			battletag: battletag,
			gamemode:  gamemode,
		})
	}
	return out, nil
}

// newest keeps only the most recent snapshot for each (battletag, gamemode).
// Dates are YYYY-MM-DD so plain string comparison sorts correctly.
func newest(snaps []snapshot) []snapshot {
	best := make(map[string]snapshot)
	for _, s := range snaps {
		key := s.battletag + "|" + s.gamemode
		if cur, seen := best[key]; !seen || s.date > cur.date {
			best[key] = s
		}
	}

	out := make([]snapshot, 0, len(best))
	for _, s := range best {
		out = append(out, s)
	}
	return out
}

func main() {
	dataRoot := flag.String("data", "./data", "root directory holding snapshot JSON")
	outPath := flag.String("out", "./output/latest.json", "where to write the flattened output")
	platform := flag.String("platform", "console", "platform the snapshots were fetched for")
	minSeconds := flag.Int("min-seconds", 300, "drop heroes with less playtime than this")
	flag.Parse()

	snaps, err := collect(*dataRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(2)
	}
	if len(snaps) == 0 {
		fmt.Fprintf(os.Stderr, "fatal: no snapshots found under %s\n", *dataRoot)
		os.Exit(2)
	}

	var rows []*overfast.PlayerRow
	var failures int

	for _, s := range newest(snaps) {
		raw, err := os.ReadFile(s.path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", s.path, err)
			failures++
			continue
		}

		row, err := overfast.Parse(raw, s.battletag, *platform, s.gamemode, s.date)
		if err != nil {
			// A player with no stats in this gamemode lands here. That's
			// expected, not fatal — keep going and report at the end.
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", s.path, err)
			failures++
			continue
		}

		// Drop noise heroes: a 3-second Jetpack Cat cameo isn't a data point.
		kept := row.Heroes[:0]
		for _, h := range row.Heroes {
			if h.TimePlayedSec >= *minSeconds {
				kept = append(kept, h)
			}
		}
		row.Heroes = kept

		// Map iteration is randomised in Go, so sort or the table reshuffles
		// on every run.
		sort.Slice(row.Heroes, func(i, j int) bool {
			return row.Heroes[i].TimePlayedSec > row.Heroes[j].TimePlayedSec
		})

		rows = append(rows, row)
	}

	if len(rows) == 0 {
		fmt.Fprintf(os.Stderr, "fatal: every snapshot failed to parse\n")
		os.Exit(2)
	}

	// Stable output ordering: gamemode, then most-played player first.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Gamemode != rows[j].Gamemode {
			return rows[i].Gamemode < rows[j].Gamemode
		}
		return rows[i].TotalTimeSec > rows[j].TotalTimeSec
	})

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(2)
	}

	body, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: marshalling output: %v\n", err)
		os.Exit(2)
	}

	// Temp file + rename so the frontend never reads a half-written file.
	tmp := *outPath + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(2)
	}
	if err := os.Rename(tmp, *outPath); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("wrote %s (%d rows, %d failures)\n", *outPath, len(rows), failures)
	if failures > 0 {
		os.Exit(1)
	}
}
