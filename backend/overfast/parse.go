package overfast

import (
	"encoding/json"
	"fmt"
)

// ---------- minimal structs: only the path to what we display ----------
// Any field not declared here is silently ignored by encoding/json,
// so this stays small even though the payload is huge.

type Player struct {
	Summary Summary `json:"summary"`
	Stats   Stats   `json:"stats"`
}

type Summary struct {
	Username    string      `json:"username"`
	Avatar      string      `json:"avatar"`
	Title       string      `json:"title"`
	Endorsement Endorsement `json:"endorsement"`
	// Unix seconds. When OverFast last scraped the profile, not when we fetched.
	LastUpdatedAt int64               `json:"last_updated_at"`
	Competitive   *SummaryCompetitive `json:"competitive"`
}

type SummaryCompetitive struct {
	PC      *Ranks `json:"pc"`
	Console *Ranks `json:"console"`
}

type Ranks struct {
	Season  int       `json:"season"`
	Tank    *RoleRank `json:"tank"`
	Damage  *RoleRank `json:"damage"`
	Support *RoleRank `json:"support"`
	Open    *RoleRank `json:"open"`
}

type RoleRank struct {
	Division string `json:"division"`
	Tier     int    `json:"tier"`
	RankIcon string `json:"rank_icon"`
	TierIcon string `json:"tier_icon"`
}

type Endorsement struct {
	Level int `json:"level"`
}

type Stats struct {
	// Pointers: the platform we didn't ask for comes back as null.
	PC      *PlatformStats `json:"pc"`
	Console *PlatformStats `json:"console"`
}

type PlatformStats struct {
	Quickplay   *GamemodeStats `json:"quickplay"`
	Competitive *GamemodeStats `json:"competitive"`
}

type GamemodeStats struct {
	// Hero slug -> categories. Value is null for heroes never played,
	// hence the pointer-free slice (nil slice is fine and iterates zero times).
	CareerStats map[string][]StatCategory `json:"career_stats"`
}

type StatCategory struct {
	Category string `json:"category"` // "game", "combat", "average", ...
	Stats    []Stat `json:"stats"`
}

type Stat struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"` // float: some values are decimals
}

// ---------- flat shape the frontend consumes ----------

type HeroRow struct {
	Hero               string  `json:"hero"`
	TimePlayedSec      int     `json:"time_played_sec"`
	GamesPlayed        int     `json:"games_played"`
	GamesWon           int     `json:"games_won"`
	WinPct             float64 `json:"win_pct"` // computed, not the API's field
	ElimsPerLife       float64 `json:"elims_per_life"`
	DeathsPer10Min     float64 `json:"deaths_per_10_min"`
	DamagePer10Min     float64 `json:"damage_per_10_min"`
	HealingPer10Min    float64 `json:"healing_per_10_min"`
	FinalBlowsPer10Min float64 `json:"final_blows_per_10_min"`
	SoloKillsPer10Min  float64 `json:"solo_kills_per_10_min"`
	ElimsPer10Min      float64 `json:"elims_per_10_min"`
	OffAssistsPer10Min float64 `json:"off_assists_per_10_min"` // supports only
	DefAssistsPer10Min float64 `json:"def_assists_per_10_min"` // supports only
	// Seconds per 10 minutes played.
	ObjTimePer10Min    float64 `json:"obj_time_per_10_min"`
	ObjContestPer10Min float64 `json:"obj_contest_per_10_min"`
	OnFirePer10Min     float64 `json:"on_fire_per_10_min"`
	WeaponAccuracy     float64 `json:"weapon_accuracy"` // percent, 0-100; 0 = no weapon stat
	// Share of this player's total playtime in this gamemode. The one-trick index.
	PlaytimeShare float64 `json:"playtime_share"`
}

type PlayerRow struct {
	Battletag        string    `json:"battletag"`
	Username         string    `json:"username"`
	Avatar           string    `json:"avatar"`
	Title            string    `json:"title"`
	Endorsement      int       `json:"endorsement"`
	Platform         string    `json:"platform"` // "console" or "pc"
	Gamemode         string    `json:"gamemode"`
	SnapshotDate     string    `json:"snapshot_date"`
	TotalTimeSec     int       `json:"total_time_sec"`
	TotalGamesPlayed int       `json:"total_games_played"`
	TotalGamesWon    int       `json:"total_games_won"`
	TotalWinPct      float64   `json:"total_win_pct"`
	Heroes           []HeroRow `json:"heroes"`
	Ranks            *Ranks    `json:"ranks,omitempty"`
}

// ---------- extraction ----------

// statValue pulls a key out of a category slice. Returns the FIRST match:
// OverFast emits duplicate keys (games_won can appear three times with
// different values) and the first one is the one that squares with
// games_played arithmetic.
func statValue(cats []StatCategory, category, key string) (float64, bool) {
	for _, c := range cats {
		if c.Category != category {
			continue
		}
		for _, s := range c.Stats {
			if s.Key == key {
				return s.Value, true
			}
		}
	}
	return 0, false
}

// pick returns 0 when the key is absent, which is the right default here:
// a missing games_won means zero wins, not unknown.
func pick(cats []StatCategory, category, key string) float64 {
	v, _ := statValue(cats, category, key)
	return v
}

// accuracy normalises weapon_accuracy to 0-100. Blizzard has reported it
// both as a whole percent and as a fraction over the years; anything at or
// below 1 is treated as a fraction.
func accuracy(v float64) float64 {
	if v > 0 && v <= 1 {
		return v * 100
	}
	return v
}

// Parse turns one saved blob into a flat row.
// platform is "console" or "pc"; gamemode is "competitive" or "quickplay".
func Parse(raw []byte, battletag, platform, gamemode, snapshotDate string) (*PlayerRow, error) {
	var p Player
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("unmarshal %s: %w", battletag, err)
	}

	var plat *PlatformStats
	switch platform {
	case "console":
		plat = p.Stats.Console
	case "pc":
		plat = p.Stats.PC
	default:
		return nil, fmt.Errorf("unknown platform %q", platform)
	}
	if plat == nil {
		return nil, fmt.Errorf("no %s stats for %s", platform, battletag)
	}

	var gm *GamemodeStats
	switch gamemode {
	case "competitive":
		gm = plat.Competitive
	case "quickplay":
		gm = plat.Quickplay
	default:
		return nil, fmt.Errorf("unknown gamemode %q", gamemode)
	}
	if gm == nil {
		return nil, fmt.Errorf("no %s/%s stats for %s", platform, gamemode, battletag)
	}

	row := &PlayerRow{
		Battletag:    battletag,
		Username:     p.Summary.Username,
		Avatar:       p.Summary.Avatar,
		Title:        p.Summary.Title,
		Endorsement:  p.Summary.Endorsement.Level,
		Platform:     platform,
		Gamemode:     gamemode,
		SnapshotDate: snapshotDate,
		Heroes:       []HeroRow{}, // empty, not null, in the JSON
	}

	if gamemode == "competitive" && p.Summary.Competitive != nil {
		if platform == "console" {
			row.Ranks = p.Summary.Competitive.Console
		} else {
			row.Ranks = p.Summary.Competitive.PC
		}
	}

	// Totals come from the special "all-heroes" key.
	if all, ok := gm.CareerStats["all-heroes"]; ok {
		row.TotalTimeSec = int(pick(all, "game", "time_played"))
		row.TotalGamesPlayed = int(pick(all, "game", "games_played"))
		row.TotalGamesWon = int(pick(all, "game", "games_won"))
		if row.TotalGamesPlayed > 0 {
			row.TotalWinPct = float64(row.TotalGamesWon) / float64(row.TotalGamesPlayed) * 100
		}
	}

	for hero, cats := range gm.CareerStats {
		if hero == "all-heroes" || len(cats) == 0 {
			continue
		}

		h := HeroRow{
			Hero:               hero,
			TimePlayedSec:      int(pick(cats, "game", "time_played")),
			GamesPlayed:        int(pick(cats, "game", "games_played")),
			GamesWon:           int(pick(cats, "game", "games_won")),
			ElimsPerLife:       pick(cats, "average", "eliminations_per_life"),
			DeathsPer10Min:     pick(cats, "average", "deaths_avg_per_10_min"),
			DamagePer10Min:     pick(cats, "average", "hero_damage_done_avg_per_10_min"),
			HealingPer10Min:    pick(cats, "average", "healing_done_avg_per_10_min"),
			FinalBlowsPer10Min: pick(cats, "average", "final_blows_avg_per_10_min"),
			SoloKillsPer10Min:  pick(cats, "average", "solo_kills_avg_per_10_min"),
			ElimsPer10Min:      pick(cats, "average", "eliminations_avg_per_10_min"),
			OffAssistsPer10Min: pick(cats, "assists", "offensive_assists_avg_per_10_min"),
			DefAssistsPer10Min: pick(cats, "assists", "defensive_assists_avg_per_10_min"),
			ObjTimePer10Min:    pick(cats, "average", "objective_time_avg_per_10_min"),
			ObjContestPer10Min: pick(cats, "average", "obj_contest_time_avg_per_10_min"),
			OnFirePer10Min:     pick(cats, "average", "time_spent_on_fire_avg_per_10_min"),
			WeaponAccuracy:     accuracy(pick(cats, "combat", "weapon_accuracy")),
		}

		// Computed, NOT the API's win_percentage field. That field is wrong:
		// it reports 78% for a hero with 1 game played and 0 won.
		if h.GamesPlayed > 0 {
			h.WinPct = float64(h.GamesWon) / float64(h.GamesPlayed) * 100
		}
		if row.TotalTimeSec > 0 {
			h.PlaytimeShare = float64(h.TimePlayedSec) / float64(row.TotalTimeSec) * 100
		}

		row.Heroes = append(row.Heroes, h)
	}

	return row, nil
}
