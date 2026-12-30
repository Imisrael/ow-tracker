package main

import (
	"testing"

	"israelimru.com/ow-tracker/overfast"
)

// row builds a comp snapshot: date, season number on the profile, games so far.
func row(date string, season, games int) *overfast.PlayerRow {
	return &overfast.PlayerRow{
		Battletag: "p", Gamemode: "competitive", SnapshotDate: date,
		TotalGamesPlayed: games, TotalGamesWon: games / 2, TotalTimeSec: games * 600,
		Ranks: &overfast.Ranks{Season: season},
	}
}

func seasonsOf(t *testing.T, groups ...parsedGroup) map[int]*overfast.PlayerRow {
	t.Helper()
	ss := buildSeasons(groups, 0)
	got := map[int]*overfast.PlayerRow{}
	for _, a := range ss.Seasons {
		for _, r := range a.Rows {
			if r.Battletag == groups[0].battletag {
				got[a.Season] = r
			}
		}
	}
	return got
}

func TestSeasonEndsCleanly(t *testing.T) {
	g := parsedGroup{"p", "console", "competitive", []*overfast.PlayerRow{
		row("10-01", 25, 10), row("10-02", 25, 20), row("10-03", 25, 30),
		row("10-04", 26, 2), row("10-05", 26, 5),
	}}
	got := seasonsOf(t, g)
	if got[25] == nil || got[25].TotalGamesPlayed != 30 {
		t.Fatalf("S25 final should be 30 games, got %+v", got[25])
	}
	if got[26] == nil || got[26].TotalGamesPlayed != 5 {
		t.Fatalf("S26 so far should be 5 games, got %+v", got[26])
	}
}

// Season number flips on everyone's profile, but this player hasn't played,
// so their stats are still last season's. They must not count as S26.
func TestSeasonFlipsBeforeReset(t *testing.T) {
	g := parsedGroup{"p", "console", "competitive", []*overfast.PlayerRow{
		row("10-01", 25, 10), row("10-02", 25, 20), row("10-03", 25, 30), row("10-04", 26, 30),
	}}
	got := seasonsOf(t, g)
	if got[26] != nil {
		t.Fatalf("stale stats leaked into S26: %+v", got[26])
	}
	if got[25] == nil || got[25].TotalGamesPlayed != 30 {
		t.Fatalf("S25 should be 30 games, got %+v", got[25])
	}
}

// Stats reset a snapshot before the profile shows the new season number.
func TestResetBeforeSeasonFlip(t *testing.T) {
	g := parsedGroup{"p", "console", "competitive", []*overfast.PlayerRow{
		row("10-01", 25, 10), row("10-02", 25, 30),
		row("10-03", 25, 1), row("10-04", 26, 4), row("10-05", 26, 6),
	}}
	got := seasonsOf(t, g)
	if got[25] == nil || got[25].TotalGamesPlayed != 30 {
		t.Fatalf("S25 should end at 30 games, got %+v", got[25])
	}
	if got[26] == nil || got[26].TotalGamesPlayed != 6 {
		t.Fatalf("S26 should be 6 games, got %+v", got[26])
	}
}

func TestFinalFlag(t *testing.T) {
	a := parsedGroup{"a", "console", "competitive", []*overfast.PlayerRow{row("10-01", 25, 10), row("10-02", 26, 1)}}
	a.rows[1].TotalGamesPlayed, a.rows[1].TotalTimeSec = 1, 600
	ss := buildSeasons([]parsedGroup{a}, 0)
	if ss.CurrentSeason != 26 {
		t.Fatalf("current season = %d", ss.CurrentSeason)
	}
	for _, s := range ss.Seasons {
		if (s.Season == 25) != s.Final {
			t.Fatalf("season %d final=%v", s.Season, s.Final)
		}
	}
}
