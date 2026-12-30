// "Bests of the season": who holds each stat crown, and who's best on each
// hero more than one of you plays. Built from latest.json rows.

import type { Hero, Snapshot } from '../routes/+page';
import { roleOf } from '$lib/roles';

// A hero needs this much playtime before its numbers count. Without it, one
// lucky 4-minute game wins everything.
export const MIN_SEC = 30 * 60;
export const MIN_GAMES_FOR_WINPCT = 10;

// Shape of output/seasons.json, written by the loader.
export type SeasonArchive = { season: number; final: boolean; rows: Snapshot[] };
export type Seasons = { current_season: number; seasons: SeasonArchive[] };

export type Entry = { username: string; hero: string; value: number; games: number; timeSec: number };

export type Crown = {
	label: string;
	fmt: (v: number) => string;
	best: Entry | null;
	runnerUp: Entry | null;
};

type StatDef = {
	label: string;
	get: (h: Hero) => number | undefined;
	lowerIsBetter?: boolean;
	minGames?: number;
	skipZero?: boolean;
	// Only heroes of this role compete (healing: tanks' self-heal isn't healing).
	onlyRole?: 'support';
	fmt: (v: number) => string;
};

const big = (v: number) => Math.round(v).toLocaleString('en-US');

export const STATS: StatDef[] = [
	{ label: 'Healing / 10m', get: (h) => h.healing_per_10_min, onlyRole: 'support', skipZero: true, fmt: big },
	{ label: 'Damage / 10m', get: (h) => h.damage_per_10_min, skipZero: true, fmt: big },
	{ label: 'Final blows / 10m', get: (h) => h.final_blows_per_10_min, skipZero: true, fmt: (v) => v.toFixed(1) },
	{ label: 'Elims per life', get: (h) => h.elims_per_life, skipZero: true, fmt: (v) => v.toFixed(2) },
	{ label: 'Fewest deaths / 10m', get: (h) => h.deaths_per_10_min, lowerIsBetter: true, skipZero: true, fmt: (v) => v.toFixed(2) },
	{ label: 'Weapon accuracy', get: (h) => h.weapon_accuracy, skipZero: true, fmt: (v) => `${v.toFixed(0)}%` },
	{
		label: 'Win rate',
		get: (h) => h.win_pct,
		minGames: MIN_GAMES_FOR_WINPCT,
		fmt: (v) => `${v.toFixed(1)}%`
	}
];

function entries(rows: Snapshot[], def: StatDef): Entry[] {
	const out: Entry[] = [];
	for (const r of rows) {
		for (const h of r.heroes ?? []) {
			if (h.time_played_sec < MIN_SEC) continue;
			if (def.minGames && h.games_played < def.minGames) continue;
			if (def.onlyRole && roleOf(h.hero) !== def.onlyRole) continue;
			const v = def.get(h);
			if (v === undefined || v === null || Number.isNaN(v)) continue;
			if (def.skipZero && v === 0) continue;
			out.push({ username: r.username, hero: h.hero, value: v, games: h.games_played, timeSec: h.time_played_sec });
		}
	}
	return out.sort((a, b) => (def.lowerIsBetter ? a.value - b.value : b.value - a.value));
}

/** One crown per stat: the best player+hero pair across everyone. */
export function crowns(rows: Snapshot[]): Crown[] {
	return STATS.map((def) => {
		const all = entries(rows, def);
		const best = all[0] ?? null;
		// Runner-up is the best *other person*, so one player's two heroes
		// don't take both spots.
		const runnerUp = all.find((e) => best && e.username !== best.username) ?? null;
		return { label: def.label, fmt: def.fmt, best, runnerUp };
	});
}

/** The stat that decides "best" on a hero: healing for supports, damage otherwise. */
export function heroMetric(hero: string): StatDef {
	return roleOf(hero) === 'support' ? STATS[0] : STATS[1];
}

export type HeroDuel = {
	hero: string;
	metric: string;
	fmt: (v: number) => string;
	ranked: (Entry & { winPct: number })[];
};

/** Heroes that 2+ of you have real time on, with everyone ranked. */
export function heroDuels(rows: Snapshot[]): HeroDuel[] {
	const byHero = new Map<string, (Entry & { winPct: number })[]>();
	for (const r of rows) {
		for (const h of r.heroes ?? []) {
			if (h.time_played_sec < MIN_SEC) continue;
			const def = heroMetric(h.hero);
			const v = def.get(h);
			if (!v) continue;
			const list = byHero.get(h.hero) ?? [];
			list.push({
				username: r.username,
				hero: h.hero,
				value: v,
				games: h.games_played,
				timeSec: h.time_played_sec,
				winPct: h.win_pct
			});
			byHero.set(h.hero, list);
		}
	}
	return [...byHero.entries()]
		.filter(([, list]) => list.length >= 2)
		.map(([hero, list]) => {
			const def = heroMetric(hero);
			return { hero, metric: def.label, fmt: def.fmt, ranked: list.sort((a, b) => b.value - a.value) };
		})
		// Most-contested heroes first.
		.sort((a, b) => b.ranked.length - a.ranked.length || a.hero.localeCompare(b.hero));
}