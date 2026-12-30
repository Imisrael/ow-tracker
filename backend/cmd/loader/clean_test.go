package main

import (
	"testing"

	"israelimru.com/ow-tracker/overfast"
)

// snap: date, season on the profile (0 = no rank data), games so far.
func snap(date string, season, games int) *overfast.PlayerRow {
	r := &overfast.PlayerRow{
		SnapshotDate: date, TotalGamesPlayed: games,
		TotalGamesWon: games / 2, TotalTimeSec: games * 600,
	}
	if season > 0 {
		r.Ranks = &overfast.Ranks{Season: season}
	}
	return r
}

func dates(rows []*overfast.PlayerRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.SnapshotDate)
	}
	return out
}

// ElGavilan, Dec 2026: 64 comp games, then a broken profile showing 2 for a
// week, same season. The 2s are skipped and 64 stays his season total.
func TestBrokenSnapshotsMidSeason(t *testing.T) {
	c := clean([]*overfast.PlayerRow{
		snap("12-09", 26, 11), snap("12-13", 26, 64),
		snap("12-14", 26, 2), snap("12-15", 26, 2), snap("12-21", 26, 2),
	}, true)
	if len(c.chunks) != 1 || c.last().TotalGamesPlayed != 64 {
		t.Fatalf("want one chunk ending at 64 games, got %d chunks, last %+v", len(c.chunks), c.last())
	}
	if len(c.broken) != 3 || len(c.resets) != 0 {
		t.Fatalf("broken=%v resets=%v", c.broken, c.resets)
	}
}

// When the profile recovers, the next good snapshot is diffed against the
// last good one, not the broken ones.
func TestRecoveryAfterBrokenSnapshots(t *testing.T) {
	c := clean([]*overfast.PlayerRow{
		snap("2026-12-13", 26, 64), snap("2026-12-14", 26, 2), snap("2026-12-16", 26, 70),
	}, true)
	got := dates(c.chunks[0])
	if len(c.chunks) != 1 || len(got) != 2 || got[1] != "2026-12-16" {
		t.Fatalf("chunk = %v", got)
	}
	d, ok := diff(c.chunks[0][0], c.chunks[0][1])
	if !ok || d.Games != 6 || d.SpanDays != 3 {
		t.Fatalf("delta after recovery = %+v ok=%v (want 6 games over 3 days)", d, ok)
	}
}

// IzzyReal, Oct 2026: the season number flipped to 25 on Oct 7 but his
// stats only reset on Oct 15, his first game of the season. That late drop
// must still count as a real reset.
func TestLateResetStillCounts(t *testing.T) {
	c := clean([]*overfast.PlayerRow{
		snap("10-05", 24, 50), snap("10-07", 25, 50), snap("10-14", 25, 50), snap("10-15", 25, 3),
	}, true)
	if len(c.chunks) != 2 || len(c.resets) != 1 || c.resets[0] != "10-15" || len(c.broken) != 0 {
		t.Fatalf("chunks=%d resets=%v broken=%v", len(c.chunks), c.resets, c.broken)
	}
}

// Quick Play never resets, so any drop there is a broken snapshot.
func TestQuickPlayDropIsBroken(t *testing.T) {
	c := clean([]*overfast.PlayerRow{snap("12-13", 0, 400), snap("12-14", 0, 12), snap("12-15", 0, 405)}, false)
	if len(c.chunks) != 1 || c.last().TotalGamesPlayed != 405 || len(c.broken) != 1 {
		t.Fatalf("chunks=%d last=%+v broken=%v", len(c.chunks), c.last(), c.broken)
	}
}

// No season numbers at all: can't tell, so a comp drop is believed (old rule).
func TestUnknownSeasonFallsBack(t *testing.T) {
	c := clean([]*overfast.PlayerRow{snap("a", 0, 40), snap("b", 0, 3)}, true)
	if len(c.chunks) != 2 || len(c.resets) != 1 {
		t.Fatalf("chunks=%d resets=%v", len(c.chunks), c.resets)
	}
}

// Season archive: the broken week must not leak into Season 26.
func TestSeasonsIgnoreBrokenSnapshots(t *testing.T) {
	g := parsedGroup{"p", "console", "competitive", []*overfast.PlayerRow{
		row("12-08", 25, 447), row("12-09", 26, 11), row("12-13", 26, 64), row("12-14", 26, 2), row("12-21", 26, 2),
	}}
	got := seasonsOf(t, g)
	if got[26] == nil || got[26].TotalGamesPlayed != 64 {
		t.Fatalf("S26 should be 64 games, got %+v", got[26])
	}
	if got[25] == nil || got[25].TotalGamesPlayed != 447 {
		t.Fatalf("S25 should be 447 games, got %+v", got[25])
	}
}
