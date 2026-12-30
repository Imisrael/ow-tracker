package main

// clean.go decides which snapshots to trust.
//
// Career totals only ever go up, with one exception: comp stats reset when a
// new season starts. Any other drop means OverFast handed back a broken
// profile (ElGavilan on 2026-12-14: 64 comp games one day, 2 the next, and
// stuck there for a week while everyone else kept climbing). Those snapshots
// are skipped, and later ones are compared against the last good one.

import "israelimru.com/ow-tracker/overfast"

func seasonOf(r *overfast.PlayerRow) int {
	if r.Ranks == nil {
		return 0
	}
	return r.Ranks.Season
}

// cleaned is one player's snapshots for one gamemode after cleaning.
type cleaned struct {
	// Good snapshots split at real season resets, oldest first. Totals
	// never go down inside a chunk, so a chunk's last row is its best.
	chunks [][]*overfast.PlayerRow
	resets []string // dates a real reset was detected
	broken []string // dates of skipped snapshots
}

// last is the newest good snapshot.
func (c cleaned) last() *overfast.PlayerRow {
	if len(c.chunks) == 0 {
		return nil
	}
	ch := c.chunks[len(c.chunks)-1]
	return ch[len(ch)-1]
}

// clean sorts a player's snapshots (oldest first) into trusted chunks.
//
// A drop counts as a real season reset only in competitive, and only if the
// profile's season number differs from the one the current chunk started
// in. That has to allow for stats resetting lazily: a player's comp stats
// reset on their first game of the new season, which can be days after the
// season number flips (IzzyReal reset on Oct 15, a week into Season 25).
// A drop with no season change, or any drop in Quick Play (which never
// resets), is a broken snapshot.
func clean(rows []*overfast.PlayerRow, competitive bool) cleaned {
	var c cleaned
	var cur []*overfast.PlayerRow
	startSeason := 0

	for _, r := range rows {
		if len(cur) == 0 {
			cur, startSeason = []*overfast.PlayerRow{r}, seasonOf(r)
			continue
		}
		good := cur[len(cur)-1]
		if !totalsDropped(good, r) {
			cur = append(cur, r)
			if startSeason == 0 {
				startSeason = seasonOf(r)
			}
			continue
		}

		s := seasonOf(r)
		// Without season numbers on either side there's no way to tell, so
		// fall back to the old rule and believe the reset.
		unknown := s == 0 || startSeason == 0
		if competitive && (unknown || s != startSeason) {
			c.chunks = append(c.chunks, cur)
			c.resets = append(c.resets, r.SnapshotDate)
			cur, startSeason = []*overfast.PlayerRow{r}, s
			continue
		}
		c.broken = append(c.broken, r.SnapshotDate)
	}
	if len(cur) > 0 {
		c.chunks = append(c.chunks, cur)
	}
	return c
}
