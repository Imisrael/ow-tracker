package overfast

import (
	"os"
	"testing"
)

func TestHeroExtraStats(t *testing.T) {
	raw := []byte(`{"summary":{"username":"x"},"stats":{"console":{"quickplay":{"career_stats":{
	 "all-heroes":[{"category":"game","stats":[{"key":"time_played","value":1000}]}],
	 "ana":[{"category":"game","stats":[{"key":"time_played","value":1000},{"key":"games_played","value":2}]},
	        {"category":"average","stats":[{"key":"hero_damage_done_avg_per_10_min","value":4321.5},{"key":"healing_done_avg_per_10_min","value":9876},{"key":"final_blows_avg_per_10_min","value":2.3},{"key":"solo_kills_avg_per_10_min","value":1.4}]},
	        {"category":"combat","stats":[{"key":"weapon_accuracy","value":0.42}]}],
	 "reinhardt":[{"category":"game","stats":[{"key":"time_played","value":500}]},
	        {"category":"combat","stats":[{"key":"weapon_accuracy","value":0}]}]
	}}}}}`)
	row, err := Parse(raw, "x-1", "console", "quickplay", "2026-12-07")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range row.Heroes {
		switch h.Hero {
		case "ana":
			if h.DamagePer10Min != 4321.5 || h.HealingPer10Min != 9876 || h.FinalBlowsPer10Min != 2.3 || h.WeaponAccuracy != 42 || h.SoloKillsPer10Min != 1.4 {
				t.Fatalf("ana: %+v", h)
			}
		case "reinhardt":
			if h.WeaponAccuracy != 0 || h.HealingPer10Min != 0 {
				t.Fatalf("rein: %+v", h)
			}
		}
	}
}

// Checks the role-panel stats against a real saved OverFast snapshot, when
// one is present (skipped otherwise, e.g. in CI without data).
func TestRealSnapshotRoleStats(t *testing.T) {
	raw, err := os.ReadFile("../data/2026-12-10/FISTLORDE-1745-quickplay.json")
	if err != nil {
		t.Skip("no local snapshot")
	}
	row, err := Parse(raw, "FISTLORDE-1745", "console", "quickplay", "2026-12-10")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]HeroRow{}
	for _, h := range row.Heroes {
		got[h.Hero] = h
	}
	ball, ana := got["wrecking-ball"], got["ana"]
	if ball.ObjTimePer10Min != 100 || ball.ObjContestPer10Min != 60 || ball.ElimsPer10Min != 15.82 {
		t.Errorf("wrecking-ball: %+v", ball)
	}
	if ana.DefAssistsPer10Min != 12.07 || ana.OffAssistsPer10Min != 6.88 || ana.OnFirePer10Min != 30 {
		t.Errorf("ana: %+v", ana)
	}
}

func TestHasPlatformStats(t *testing.T) {
	consoleOnly := []byte(`{"stats":{"pc":null,"console":{"quickplay":{"career_stats":{}},"competitive":null}}}`)
	if !HasPlatformStats(consoleOnly, "console") || HasPlatformStats(consoleOnly, "pc") {
		t.Fatal("console-only profile misread")
	}
	if HasPlatformStats([]byte(`not json`), "console") {
		t.Fatal("garbage counted as stats")
	}
}
