package main

// history.go builds output/history.json.
//
// Every snapshot on disk is a lifetime total, so "what happened on a day" is
// today's totals minus the previous snapshot's. This file does that diffing
// for every (player, gamemode) and also records the rank on every comp
// snapshot, which is the only rank history there is: OverFast only ever
// reports the current rank.

import (
	"fmt"
	"os"
	"sort"
	"time"

	"israelimru.com/ow-tracker/overfast"
)

// HeroDelta is one hero's activity between two snapshots.
type HeroDelta struct {
	Games   int `json:"games"`
	Won     int `json:"won"`
	TimeSec int `json:"time_sec"`
}

// DayDelta is the activity between two consecutive snapshots.
//
// Date is the EARLIER snapshot's date. The fetcher runs once a day in the
// early afternoon, so the window "Mon fetch -> Tue fetch" is mostly Monday
// evening play; filing it under Monday puts it on the day people played.
// SpanDays is 1 normally and more when fetches were missed, in which case
// the activity can't be pinned to a single day.
type DayDelta struct {
	Date     string               `json:"date"`
	SpanDays int                  `json:"span_days"`
	Games    int                  `json:"games"`
	Won      int                  `json:"won"`
	TimeSec  int                  `json:"time_sec"`
	Heroes   map[string]HeroDelta `json:"heroes,omitempty"`
}

type ModeHistory struct {
	FirstSnapshot string     `json:"first_snapshot"`
	LastSnapshot  string     `json:"last_snapshot"`
	Days          []DayDelta `json:"days"`
	// Dates where comp totals reset for a new season. That window is skipped
	// rather than recorded.
	Resets []string `json:"resets,omitempty"`
	// Dates of broken snapshots (totals dropped mid-season). Skipped; the
	// next good snapshot is diffed against the last good one instead.
	Broken []string `json:"broken,omitempty"`
}

type RankLite struct {
	Division string `json:"division"`
	Tier     int    `json:"tier"`
}

type RankPoint struct {
	Date    string    `json:"date"`
	Season  int       `json:"season"`
	Tank    *RankLite `json:"tank,omitempty"`
	Damage  *RankLite `json:"damage,omitempty"`
	Support *RankLite `json:"support,omitempty"`
	Open    *RankLite `json:"open,omitempty"`
}

// PlayerHistory is one player on one platform. Someone who plays on both
// shows up twice, once per platform.
type PlayerHistory struct {
	Battletag string                  `json:"battletag"`
	Platform  string                  `json:"platform"`
	Username  string                  `json:"username"`
	Avatar    string                  `json:"avatar"`
	Modes     map[string]*ModeHistory `json:"modes"`
	Ranks     []RankPoint             `json:"ranks"`
}

type History struct {
	// Date of the newest snapshot: the "today" for 7/30-day windows.
	Generated string          `json:"generated"`
	Players   []PlayerHistory `json:"players"`
}

func lite(r *overfast.RoleRank) *RankLite {
	if r == nil {
		return nil
	}
	return &RankLite{Division: r.Division, Tier: r.Tier}
}

func daysBetween(a, b string) int {
	ta, errA := time.Parse("2006-01-02", a)
	tb, errB := time.Parse("2006-01-02", b)
	if errA != nil || errB != nil {
		return 1
	}
	return int(tb.Sub(ta).Hours() / 24)
}

// totalsDropped reports a season reset: lifetime totals only ever go up,
// except when comp stats reset at the start of a season.
func totalsDropped(prev, cur *overfast.PlayerRow) bool {
	return cur.TotalGamesPlayed < prev.TotalGamesPlayed ||
		cur.TotalGamesWon < prev.TotalGamesWon ||
		cur.TotalTimeSec < prev.TotalTimeSec
}

// diff returns the activity between two rows, or ok=false if the totals went
// backwards (season reset).
func diff(prev, cur *overfast.PlayerRow) (DayDelta, bool) {
	d := DayDelta{
		Date:     prev.SnapshotDate,
		SpanDays: daysBetween(prev.SnapshotDate, cur.SnapshotDate),
		Games:    cur.TotalGamesPlayed - prev.TotalGamesPlayed,
		Won:      cur.TotalGamesWon - prev.TotalGamesWon,
		TimeSec:  cur.TotalTimeSec - prev.TotalTimeSec,
	}
	if totalsDropped(prev, cur) {
		return d, false
	}

	before := make(map[string]overfast.HeroRow, len(prev.Heroes))
	for _, h := range prev.Heroes {
		before[h.Hero] = h
	}
	for _, h := range cur.Heroes {
		p := before[h.Hero] // zero value if the hero is new
		hd := HeroDelta{
			Games:   h.GamesPlayed - p.GamesPlayed,
			Won:     h.GamesWon - p.GamesWon,
			TimeSec: h.TimePlayedSec - p.TimePlayedSec,
		}
		// Per-hero values occasionally wobble; drop anything nonsensical
		// rather than poison the day.
		if hd.Games < 0 || hd.Won < 0 || hd.TimeSec < 0 {
			continue
		}
		if hd.Games == 0 && hd.TimeSec == 0 {
			continue
		}
		if d.Heroes == nil {
			d.Heroes = make(map[string]HeroDelta)
		}
		d.Heroes[h.Hero] = hd
	}
	return d, true
}

// parsedGroup is every snapshot of one (player, gamemode) that parsed, oldest
// first. Parsing is the slow part, so it's done once and shared by
// buildHistory and buildSeasons.
type parsedGroup struct {
	battletag string
	platform  string
	gamemode  string
	rows      []*overfast.PlayerRow
}

func (g parsedGroup) key() string { return g.battletag + "|" + g.platform + "|" + g.gamemode }

// parseAll parses EVERY snapshot (not just the newest). Unparseable files are
// logged and skipped; they never fail the run.
func parseAll(snaps []snapshot) []parsedGroup {
	byKey := make(map[string][]snapshot)
	for _, s := range snaps {
		byKey[s.key()] = append(byKey[s.key()], s)
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var out []parsedGroup
	for _, k := range keys {
		group := byKey[k]
		sort.Slice(group, func(i, j int) bool { return group[i].date < group[j].date })

		var rows []*overfast.PlayerRow
		for _, s := range group {
			raw, err := os.ReadFile(s.path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "history: read %s: %v\n", s.path, err)
				continue
			}
			row, err := overfast.Parse(raw, s.battletag, s.platform, s.gamemode, s.date)
			if err != nil {
				fmt.Fprintf(os.Stderr, "history: parse %s: %v\n", s.path, err)
				continue
			}
			rows = append(rows, row)
		}
		if len(rows) > 0 {
			out = append(out, parsedGroup{group[0].battletag, group[0].platform, group[0].gamemode, rows})
		}
	}
	return out
}

// buildHistory diffs consecutive snapshots into per-day activity.
func buildHistory(groups []parsedGroup) *History {
	players := make(map[string]*PlayerHistory)
	h := &History{}

	for _, g := range groups {
		rows := g.rows
		bt, gm := g.battletag, g.gamemode
		newest := rows[len(rows)-1]
		pk := bt + "|" + g.platform
		p, ok := players[pk]
		if !ok {
			p = &PlayerHistory{Battletag: bt, Platform: g.platform, Modes: map[string]*ModeHistory{}, Ranks: []RankPoint{}}
			players[pk] = p
		}
		p.Username, p.Avatar = newest.Username, newest.Avatar

		mh := &ModeHistory{
			FirstSnapshot: rows[0].SnapshotDate,
			LastSnapshot:  newest.SnapshotDate,
			Days:          []DayDelta{},
		}
		c := clean(rows, gm == "competitive")
		mh.Resets, mh.Broken = c.resets, c.broken
		for _, ch := range c.chunks {
			for i := 1; i < len(ch); i++ {
				if d, ok := diff(ch[i-1], ch[i]); ok {
					mh.Days = append(mh.Days, d)
				}
			}
		}
		p.Modes[gm] = mh

		if gm == "competitive" {
			for _, r := range rows {
				if r.Ranks == nil {
					continue
				}
				p.Ranks = append(p.Ranks, RankPoint{
					Date:    r.SnapshotDate,
					Season:  r.Ranks.Season,
					Tank:    lite(r.Ranks.Tank),
					Damage:  lite(r.Ranks.Damage),
					Support: lite(r.Ranks.Support),
					Open:    lite(r.Ranks.Open),
				})
			}
		}

		if newest.SnapshotDate > h.Generated {
			h.Generated = newest.SnapshotDate
		}
	}

	for _, p := range players {
		h.Players = append(h.Players, *p)
	}
	sort.Slice(h.Players, func(i, j int) bool {
		if h.Players[i].Platform != h.Players[j].Platform {
			return h.Players[i].Platform < h.Players[j].Platform
		}
		return h.Players[i].Username < h.Players[j].Username
	})
	return h
}
