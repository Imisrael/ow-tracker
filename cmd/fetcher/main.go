package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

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
	for _, player := range overfast.Players {
		for _, gameMode := range overfast.GameModes {

			data, err := overfast.Fetch(player, gameMode, overfast.Platforms[0])
			if err != nil {
				fmt.Println("Error fetching data for", player, ":", err)
				return
			}
			name := fmt.Sprintf("%s-%s.json", player, gameMode)
			path := filepath.Join(dateDir, name)
			if err := os.WriteFile(path, data, 0644); err != nil {
				fmt.Println("Error writing data to file for", player, ":", err)
				return
			}
			fmt.Println("Data fetched and written to " + path + " successfully.")

		}
	}
}
