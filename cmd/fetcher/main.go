package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"israelimru.com/ow-tracker/overfast"
)

func main() {

	dataRoot := flag.String("data", "./data", "root directory for snapshot JSON")
	flag.Parse()

	dateDir, err := overfast.MakeDateDir(*dataRoot)
	if err != nil {
		fmt.Println("Error creating date directory:", err)
		return
	}
	var failures int
	for _, player := range overfast.Players {
		for _, gameMode := range overfast.GameModes {

			data, err := overfast.Fetch(player, gameMode, overfast.Platforms[0])
			if err != nil {
				fmt.Fprintf(os.Stderr, "fetch failed: %v\n", err)
				failures++
				time.Sleep(2 * time.Second)
				continue
			}
			name := fmt.Sprintf("%s-%s.json", player, gameMode)
			path := filepath.Join(dateDir, name)
			if err := os.WriteFile(path, data, 0644); err != nil {
				fmt.Println("Error writing data to file for", player, ":", err)
				return
			}
			fmt.Printf("done: %d failed\n", failures)
			if failures > 0 {
				os.Exit(1)
			}
			fmt.Println("Data fetched and written to " + path + " successfully.")

		}
	}
}
