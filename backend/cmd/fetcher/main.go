package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"israelimru.com/ow-tracker/overfast"
)

// Saves one file per player per platform into today's folder, e.g.
// data/2026-12-22/IzzyReal-11893.pc.json. A platform is only saved if the
// player actually has stats there. One failed player never stops the rest;
// the exit code is 1 if anything failed.
func main() {
	dataRoot := flag.String("data", "./data", "root directory for snapshot JSON")
	flag.Parse()

	dateDir, err := overfast.MakeDateDir(*dataRoot)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error creating date directory:", err)
		os.Exit(2)
	}

	var saved, skipped, failures int
	for _, player := range overfast.Players {
		for _, platform := range overfast.Platforms {
			data, err := overfast.FetchPlayer(player, platform)
			if err != nil {
				fmt.Fprintf(os.Stderr, "fetch failed: %v\n", err)
				failures++
				continue
			}
			if !overfast.HasPlatformStats(data, platform) {
				skipped++ // e.g. a console-only player asked for PC
				continue
			}
			path := filepath.Join(dateDir, fmt.Sprintf("%s.%s.json", player, platform))
			if err := os.WriteFile(path, data, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
				failures++
				continue
			}
			saved++
			fmt.Println("saved", path)
		}
	}

	fmt.Printf("done: %d saved, %d skipped (no stats on that platform), %d failed\n", saved, skipped, failures)
	if failures > 0 {
		os.Exit(1)
	}
}
