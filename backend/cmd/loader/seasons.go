package main

// seasons.go builds output/seasons.json: every player's comp stats at the end
// of each season we have snapshots for, plus the in-progress season.
//
// Comp stats add up over a season and reset when the next one starts. So each
// player's comp history splits into chunks at the resets, and the last
// snapshot of a chunk holds that season's final numbers.

import (
	"sort"

	"israelimru.com/ow-tracker/overfast"
)

type SeasonArchive struct {
	Season int `json:"season"`
	// Final: the season is over. Otherwise these are "so far" numbers.
	Final bool                  `json:"final"`
	Rows  []*overfast.PlayerRow `json:"rows"`
}

type Seasons struct {
	CurrentSeason int             `json:"current_season"`
	Seasons       []SeasonArchive `json:"seasons"` // newest first
}

// chunkSeason labels a chunk by the season most of its snapshots report.
// Using the majority (not the last snapshot) keeps a chunk labelled right
// even if Blizzard flips the season number a day before stats reset, or
// after. Returns 0 if no snapshot in the chunk has rank data.
func chunkSeason(rows []*overfast.PlayerRow) int {
	count := map[int]int{}
	for _, r := range rows {
		if r.Ranks != nil && r.Ranks.Season > 0 {
			count[r.Ranks.Season]++
		}
	}
	best, n := 0, 0
	for s, c := range count {
		if c > n || (c == n && s > best) {
			best, n = s, c
		}
	}
	return best
}

// trimmed copies a row with heroes under minSeconds dropped and the rest
// sorted by playtime, matching latest.json. It copies so the shared parsed
// rows are never modified.
func trimmed(r *overfast.PlayerRow, minSeconds int) *overfast.PlayerRow {
	c := *r
	// Empty, not nil: nil would be written as "heroes": null.
	c.Heroes = []overfast.HeroRow{}
	for _, h := range r.Heroes {
		if h.TimePlayedSec >= minSeconds {
			c.Heroes = append(c.Heroes, h)
		}
	}
	sort.Slice(c.Heroes, func(i, j int) bool { return c.Heroes[i].TimePlayedSec > c.Heroes[j].TimePlayedSec })
	return &c
}

func buildSeasons(groups []parsedGroup, minSeconds int) *Seasons {
	out := &Seasons{Seasons: []SeasonArchive{}}
	bySeason := map[int]map[string]*overfast.PlayerRow{}

	for _, g := range groups {
		if g.gamemode != "competitive" {
			continue
		}
		for _, r := range g.rows {
			if r.Ranks != nil && r.Ranks.Season > out.CurrentSeason {
				out.CurrentSeason = r.Ranks.Season
			}
		}

		// Split at real season resets, with broken snapshots left out.
		chunks := clean(g.rows, true).chunks

		for _, chunk := range chunks {
			season := chunkSeason(chunk)
			if season == 0 {
				continue
			}
			last := chunk[len(chunk)-1]
			if last.TotalGamesPlayed == 0 {
				continue // reset but hasn't played yet: nothing to show
			}
			if bySeason[season] == nil {
				bySeason[season] = map[string]*overfast.PlayerRow{}
			}
			// Keyed by player AND platform: PC and console are separate rows.
			// If one season somehow has two chunks, the later chunk wins
			// since chunks are in date order.
			bySeason[season][g.battletag+"|"+g.platform] = trimmed(last, minSeconds)
		}
	}

	for season, players := range bySeason {
		a := SeasonArchive{Season: season, Final: season < out.CurrentSeason}
		for _, r := range players {
			a.Rows = append(a.Rows, r)
		}
		sort.Slice(a.Rows, func(i, j int) bool { return a.Rows[i].TotalTimeSec > a.Rows[j].TotalTimeSec })
		out.Seasons = append(out.Seasons, a)
	}
	sort.Slice(out.Seasons, func(i, j int) bool { return out.Seasons[i].Season > out.Seasons[j].Season })
	return out
}
