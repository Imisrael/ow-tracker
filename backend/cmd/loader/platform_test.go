package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"israelimru.com/ow-tracker/overfast"
)

func TestParseName(t *testing.T) {
	cases := []struct {
		in, bt, plat string
		modes        int
		ok           bool
	}{
		{"IzzyReal-11893.pc.json", "IzzyReal-11893", "pc", 2, true},
		{"IzzyReal-11893.console.json", "IzzyReal-11893", "console", 2, true},
		{"IzzyReal-11893-competitive.json", "IzzyReal-11893", "console", 1, true}, // old format
		{"IzzyReal-11893-quickplay.json", "IzzyReal-11893", "console", 1, true},
		{"IzzyReal-11893.xbox.json", "", "", 0, false},
		{"notes.txt.json", "", "", 0, false},
	}
	for _, c := range cases {
		bt, plat, modes, ok := parseName(c.in)
		if ok != c.ok || bt != c.bt || plat != c.plat || len(modes) != c.modes {
			t.Errorf("%s: got (%q, %q, %d modes, %v)", c.in, bt, plat, len(modes), ok)
		}
	}
}

// One player on both platforms must end up as two separate series
// everywhere: latest keys, history players and season rows.
func TestPlatformsNeverMix(t *testing.T) {
	g := []parsedGroup{
		{"izzy", "console", "competitive", []*overfast.PlayerRow{row("2026-12-20", 26, 40)}},
		{"izzy", "pc", "competitive", []*overfast.PlayerRow{row("2026-12-20", 26, 7)}},
	}
	for i := range g {
		for _, r := range g[i].rows {
			r.Battletag, r.Platform = "izzy", g[i].platform
		}
	}
	if g[0].key() == g[1].key() {
		t.Fatal("console and pc share a key")
	}

	h := buildHistory(g)
	if len(h.Players) != 2 {
		t.Fatalf("history should have 2 entries (one per platform), got %d", len(h.Players))
	}

	ss := buildSeasons(g, 0)
	if len(ss.Seasons) != 1 || len(ss.Seasons[0].Rows) != 2 {
		t.Fatalf("season 26 should have 2 rows, got %+v", ss.Seasons)
	}
	games := map[string]int{}
	for _, r := range ss.Seasons[0].Rows {
		games[r.Platform] = r.TotalGamesPlayed
	}
	if games["console"] != 40 || games["pc"] != 7 {
		t.Fatalf("platform rows mixed up: %v", games)
	}
}

// A new-style file expands to both gamemodes; old files stay one mode each.
func TestCollectBothFormats(t *testing.T) {
	dir := t.TempDir()
	day := filepath.Join(dir, "2026-12-22")
	os.MkdirAll(day, 0o755)
	for _, f := range []string{"a-1.pc.json", "a-1.console.json", "b-2-competitive.json"} {
		os.WriteFile(filepath.Join(day, f), []byte("{}"), 0o644)
	}
	snaps, err := collect(dir)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, s := range snaps {
		keys[s.key()] = true
	}
	for _, k := range []string{"a-1|pc|competitive", "a-1|pc|quickplay", "a-1|console|competitive", "a-1|console|quickplay", "b-2|console|competitive"} {
		if !keys[k] {
			t.Errorf("missing %s (got %v)", k, keys)
		}
	}
	if len(snaps) != 5 {
		t.Errorf("want 5 snapshots, got %d", len(snaps))
	}
}

// A row with no hero over the playtime cutoff must still have an empty
// heroes list, not null (null crashed the page).
func TestTrimmedNeverNull(t *testing.T) {
	r := &overfast.PlayerRow{Heroes: []overfast.HeroRow{{Hero: "ana", TimePlayedSec: 10}}}
	got := trimmed(r, 300)
	if got.Heroes == nil || len(got.Heroes) != 0 {
		t.Fatalf("heroes = %#v, want empty non-nil", got.Heroes)
	}
	b, _ := json.Marshal(got)
	if !strings.Contains(string(b), `"heroes":[]`) {
		t.Fatalf("json has %s", b)
	}
}
