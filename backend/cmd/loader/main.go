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
var platforms = []string{"console", "pc"}

// snapshot identifies one player, platform and gamemode in a saved blob. A
// new-style file holds both gamemodes, so it shows up as two snapshots.
type snapshot struct {
	path      string
	date      string // YYYY-MM-DD, taken from the parent directory
	battletag string
	platform  string // "console" or "pc"
	gamemode  string
}

// key identifies a snapshot series: the same player on PC and on console
// are two separate series and never mix.
func (s snapshot) key() string { return s.battletag + "|" + s.platform + "|" + s.gamemode }

// parseName reads a snapshot filename. Two formats:
//
//	IzzyReal-11893.pc.json            current: one file per platform, both modes
//	IzzyReal-11893-competitive.json   old: one file per mode, always console
//
// Battletags contain a dash but never a dot, so the platform is whatever
// follows the last dot.
func parseName(base string) (battletag, platform string, modes []string, ok bool) {
	name := strings.TrimSuffix(base, ".json")
	if i := strings.LastIndex(name, "."); i > 0 {
		for _, p := range platforms {
			if name[i+1:] == p {
				return name[:i], p, gamemodes, true
			}
		}
		return "", "", nil, false
	}
	for _, gm := range gamemodes {
		if trimmed, found := strings.CutSuffix(name, "-"+gm); found {
			return trimmed, "console", []string{gm}, true
		}
	}
	return "", "", nil, false
}

func collect(dataRoot string) ([]snapshot, error) {
	paths, err := filepath.Glob(filepath.Join(dataRoot, "*", "*.json"))
	if err != nil {
		return nil, fmt.Errorf("globbing %s: %w", dataRoot, err)
	}

	var out []snapshot
	for _, p := range paths {
		battletag, platform, modes, ok := parseName(filepath.Base(p))
		if !ok {
			// Not a snapshot we recognise (stray file, temp leftover). Skip it
			// rather than failing the whole run.
			fmt.Fprintf(os.Stderr, "skipping unrecognised file: %s\n", p)
			continue
		}
		for _, gm := range modes {
			out = append(out, snapshot{
				path:      p,
				date:      filepath.Base(filepath.Dir(p)),
				battletag: battletag,
				platform:  platform,
				gamemode:  gm,
			})
		}
	}
	return out, nil
}

// newest keeps only the most recent snapshot for each series.
// Dates are YYYY-MM-DD so plain string comparison sorts correctly.
func newest(snaps []snapshot) []snapshot {
	best := make(map[string]snapshot)
	for _, s := range snaps {
		if cur, seen := best[s.key()]; !seen || s.date > cur.date {
			best[s.key()] = s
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
	minSeconds := flag.Int("min-seconds", 300, "drop heroes with less playtime than this")
	histPath := flag.String("history", "./output/history.json", "where to write per-day history (empty to skip)")
	seasonsPath := flag.String("seasons", "./output/seasons.json", "where to write per-season comp stats (empty to skip)")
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

	// Parse every snapshot once; history, seasons and the broken-snapshot
	// check below all use it.
	groups := parseAll(snaps)
	lastGood := map[string]*overfast.PlayerRow{}
	for _, g := range groups {
		if r := clean(g.rows, g.gamemode == "competitive").last(); r != nil {
			lastGood[g.key()] = r
		}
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

		row, err := overfast.Parse(raw, s.battletag, s.platform, s.gamemode, s.date)
		if err != nil {
			// A player with no stats in this gamemode lands here. That's
			// expected, not fatal — keep going and report at the end.
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", s.path, err)
			failures++
			continue
		}

		// If the newest snapshot is broken (totals dropped mid-season), show
		// the last good one instead. Copy it: the parsed rows are shared.
		if good := lastGood[s.key()]; good != nil && good.SnapshotDate != row.SnapshotDate {
			fmt.Fprintf(os.Stderr, "%s %s %s: newest snapshot (%s) looks broken, using %s instead\n",
				s.battletag, s.platform, s.gamemode, row.SnapshotDate, good.SnapshotDate)
			c := *good
			c.Heroes = append([]overfast.HeroRow(nil), good.Heroes...)
			row = &c
		}

		// Drop noise heroes: a 3-second Jetpack Cat cameo isn't a data point.
		kept := make([]overfast.HeroRow, 0, len(row.Heroes)) // never null in the JSON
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

	// Stable output ordering: platform, gamemode, then most-played first.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Platform != rows[j].Platform {
			return rows[i].Platform < rows[j].Platform
		}
		if rows[i].Gamemode != rows[j].Gamemode {
			return rows[i].Gamemode < rows[j].Gamemode
		}
		return rows[i].TotalTimeSec > rows[j].TotalTimeSec
	})

	if err := writeJSON(*outPath, rows); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(2)
	}

	// History and seasons are bonuses: if either fails, latest.json is still
	// good, so log it and carry on rather than block the deploy.
	{
		if *histPath != "" {
			h := buildHistory(groups)
			if err := writeJSON(*histPath, h); err != nil {
				fmt.Fprintf(os.Stderr, "history: %v\n", err)
			} else {
				fmt.Printf("wrote %s (%d players, through %s)\n", *histPath, len(h.Players), h.Generated)
			}
		}

		if *seasonsPath != "" {
			ss := buildSeasons(groups, *minSeconds)
			if err := writeJSON(*seasonsPath, ss); err != nil {
				fmt.Fprintf(os.Stderr, "seasons: %v\n", err)
			} else {
				var list []string
				for _, a := range ss.Seasons {
					tag := "live"
					if a.Final {
						tag = "final"
					}
					list = append(list, fmt.Sprintf("S%d %s (%d players)", a.Season, tag, len(a.Rows)))
				}
				fmt.Printf("wrote %s: %s\n", *seasonsPath, strings.Join(list, ", "))
			}
		}
	}

	fmt.Printf("wrote %s (%d rows, %d failures)\n", *outPath, len(rows), failures)
	if failures > 0 {
		os.Exit(1)
	}
}

// writeJSON marshals v and writes it via temp file + rename, so the frontend
// never reads a half-written file.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling %s: %w", path, err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
