package overfast

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// BaseUrl is a var only so tests can point it at a fake server.
var BaseUrl = "https://overfast-api.tekrop.fr"

// retryDelay is the wait before the first retry (it grows each attempt).
var retryDelay = 5 * time.Second

const (
	IZZY   = "IzzyReal-11893"
	GABE   = "ElGavilan-11546"
	MIKEQ  = "MQniverse-1459"
	GEORGE = "FISTLORDE-1745"
	ANDY   = "RubyLich-113728"
)

var Players = []string{IZZY, MIKEQ, GEORGE, ANDY, GABE}
var Platforms = []string{"console", "pc"}

var client = &http.Client{Timeout: 30 * time.Second}

// FetchPlayer gets one player's full profile for one platform. The response
// holds both gamemodes, so one request covers comp and quick play.
// Server errors (Blizzard hiccups come back as 5xx) are retried twice.
func FetchPlayer(player, platform string) ([]byte, error) {
	url := BaseUrl + "/players/" + player + "?platform=" + platform

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			time.Sleep(time.Duration(attempt-1) * retryDelay)
		}
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()

		switch {
		case resp.StatusCode == http.StatusOK && readErr == nil:
			return body, nil
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("status %d for %s (%s): %.300s", resp.StatusCode, player, platform, body)
			continue // worth retrying
		default:
			// 404 (renamed / not found) and other 4xx won't fix themselves.
			return nil, fmt.Errorf("status %d for %s (%s): %.300s", resp.StatusCode, player, platform, body)
		}
	}
	return nil, lastErr
}

// HasPlatformStats reports whether a profile has any stats for a platform.
// Asking for PC on a console-only player still returns 200, just with
// "pc": null, and there's no point saving that.
func HasPlatformStats(data []byte, platform string) bool {
	var p Player
	if err := json.Unmarshal(data, &p); err != nil {
		return false
	}
	ps := p.Stats.Console
	if platform == "pc" {
		ps = p.Stats.PC
	}
	return ps != nil && (ps.Quickplay != nil || ps.Competitive != nil)
}

func MakeDateDir(dataRoot string) (string, error) {
	day := time.Now().UTC().Format("2006-01-02")
	dir := filepath.Join(dataRoot, day)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	return dir, nil
}
