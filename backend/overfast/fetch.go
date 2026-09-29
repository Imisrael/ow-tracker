package overfast

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	BaseUrl = "https://overfast-api.tekrop.fr"
	IZZY    = "IzzyReal-11893"
	GABE    = "ElGavilan-11546"
	MIKEQ   = "MQniverse-1459"
	GEORGE  = "FISTLORDE-1745"
	ANDY    = "Mi1fhunt3r-1355"
)

var Players = []string{IZZY, MIKEQ, GEORGE, ANDY, GABE}
var GameModes = []string{"competitive", "quickplay"}
var Platforms = []string{"console", "pc"}

var client = &http.Client{Timeout: 30 * time.Second}

func Fetch(player, gameMode, platform string) ([]byte, error) {
	urlSuffix := "/players/" + player + "?game_mode=" + gameMode + "&platform=" + platform

	req, err := http.NewRequest("GET", BaseUrl+urlSuffix, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("status %d for %s (%s): %s", resp.StatusCode, player, gameMode, snippet)
	}

	return io.ReadAll(resp.Body)
}

func MakeDateDir(dataRoot string) (string, error) {
	day := time.Now().UTC().Format("2006-01-02")
	dir := filepath.Join(dataRoot, day)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	return dir, nil
}
