// Types for output/history.json plus every trend calculation the /trends
// page shows. Pure functions only: no Svelte in here, so it's easy to test
// and easy to add new views on top of.

export type Mode = 'quickplay' | 'competitive';

export type HeroDelta = { games: number; won: number; time_sec: number };

export type DayDelta = {
	date: string; // the day the play happened (earlier of the two snapshots)
	span_days: number; // >1 when fetches were missed; can't pin to one day
	games: number;
	won: number;
	time_sec: number;
	heroes?: Record<string, HeroDelta>;
};

export type ModeHistory = {
	first_snapshot: string;
	last_snapshot: string;
	days: DayDelta[];
	resets?: string[];
};

export type RankLite = { division: string; tier: number };
export type RankRole = 'tank' | 'damage' | 'support' | 'open';

export type RankPoint = {
	date: string;
	season: number;
} & Partial<Record<RankRole, RankLite>>;

export type PlayerHistory = {
	battletag: string;
	platform?: 'console' | 'pc'; // one entry per player per platform
	username: string;
	avatar: string;
	modes: Partial<Record<Mode, ModeHistory>>;
	ranks: RankPoint[];
};

export type History = { generated: string; players: PlayerHistory[] };

// ---------- dates (all UTC so DST never shifts a day) ----------

export function addDays(date: string, n: number): string {
	const d = new Date(date + 'T00:00:00Z');
	d.setUTCDate(d.getUTCDate() + n);
	return d.toISOString().slice(0, 10);
}

/** 0 = Monday ... 6 = Sunday */
export function weekdayIdx(date: string): number {
	return (new Date(date + 'T00:00:00Z').getUTCDay() + 6) % 7;
}

export const WEEKDAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

export function dateRange(from: string, to: string): string[] {
	const out: string[] = [];
	for (let d = from; d <= to; d = addDays(d, 1)) out.push(d);
	return out;
}

export function fmtDate(date: string): string {
	return new Date(date + 'T00:00:00Z').toLocaleDateString('en-US', {
		month: 'short',
		day: 'numeric',
		timeZone: 'UTC'
	});
}

/** Last day that can have activity: the day before the newest snapshot. */
export function lastPlayDay(h: History): string {
	return addDays(h.generated, -1);
}

// ---------- totals ----------

export type Tally = { games: number; won: number; time_sec: number };

export const winPct = (t: { games: number; won: number }) =>
	t.games ? (t.won / t.games) * 100 : null;

function sum(days: DayDelta[]): Tally {
	return days.reduce(
		(t, d) => ({ games: t.games + d.games, won: t.won + d.won, time_sec: t.time_sec + d.time_sec }),
		{ games: 0, won: 0, time_sec: 0 }
	);
}

/** Activity in the last n days, ending on the last play day. */
export function windowTally(mh: ModeHistory, end: string, n: number): Tally {
	const start = addDays(end, -(n - 1));
	return sum(mh.days.filter((d) => d.date >= start && d.date <= end));
}

// ---------- calendar ----------

export type CalendarCell = {
	date: string;
	kind: 'played' | 'idle' | 'multi' | 'nodata';
	games: number;
	won: number;
	span: number;
};

/**
 * One cell per day from the first snapshot to the last play day.
 * 'multi' cells belong to a window where fetches were missed: the games are
 * shown on the first day of that window, the rest are marked as covered.
 */
export function calendar(mh: ModeHistory, end: string): CalendarCell[] {
	const byDate = new Map(mh.days.map((d) => [d.date, d]));
	const covered = new Set<string>();
	for (const d of mh.days) {
		for (let i = 1; i < d.span_days; i++) covered.add(addDays(d.date, i));
	}
	return dateRange(mh.first_snapshot, end).map((date) => {
		const d = byDate.get(date);
		if (d) {
			const kind = d.span_days > 1 ? 'multi' : d.games > 0 ? 'played' : 'idle';
			return { date, kind, games: d.games, won: d.won, span: d.span_days };
		}
		return { date, kind: covered.has(date) ? 'multi' : 'nodata', games: 0, won: 0, span: 1 };
	});
}

// ---------- streaks ----------

export type Streaks = {
	longestDays: number; // consecutive days with at least one game
	currentDays: number;
	longestWinning: number; // winning days in a row, days off don't break it
	currentWinning: number;
};

export function streaks(cells: CalendarCell[]): Streaks {
	let run = 0,
		longestDays = 0,
		win = 0,
		longestWinning = 0;
	for (const c of cells) {
		// A missed-fetch window can't prove day-by-day play, so it breaks the run.
		run = c.kind === 'played' ? run + 1 : 0;
		longestDays = Math.max(longestDays, run);

		if (c.kind === 'played') {
			win = c.won * 2 > c.games ? win + 1 : 0;
			longestWinning = Math.max(longestWinning, win);
		} else if (c.kind === 'multi') {
			win = 0;
		}
	}
	return { longestDays, currentDays: run, longestWinning, currentWinning: win };
}

// ---------- rolling form ----------

export type FormPoint = { date: string; pct: number | null; games: number; won: number };

/** Trailing-window win % per day; null when too few games to mean anything. */
export function rollingForm(mh: ModeHistory, end: string, window = 7, minGames = 5): FormPoint[] {
	const byDate = new Map(mh.days.map((d) => [d.date, d]));
	const dates = dateRange(mh.first_snapshot, end);
	return dates.map((date, i) => {
		let games = 0,
			won = 0;
		for (let j = Math.max(0, i - window + 1); j <= i; j++) {
			const d = byDate.get(dates[j]);
			if (d) {
				games += d.games;
				won += d.won;
			}
		}
		return { date, games, won, pct: games >= minGames ? (won / games) * 100 : null };
	});
}

// ---------- weekdays & weeks ----------

export type Bucket = { label: string; games: number; won: number; pct: number | null };

/** Only single-day windows count: a multi-day gap can't be split by weekday. */
export function byWeekday(mh: ModeHistory): Bucket[] {
	const b = WEEKDAYS.map((label) => ({ label, games: 0, won: 0, pct: null as number | null }));
	for (const d of mh.days) {
		if (d.span_days !== 1) continue;
		const w = b[weekdayIdx(d.date)];
		w.games += d.games;
		w.won += d.won;
	}
	for (const w of b) w.pct = winPct(w);
	return b;
}

/** Monday-start weeks, newest last. */
export function byWeek(mh: ModeHistory, end: string, count = 12): Bucket[] {
	const lastMonday = addDays(end, -weekdayIdx(end));
	const out: Bucket[] = [];
	for (let i = count - 1; i >= 0; i--) {
		const start = addDays(lastMonday, -7 * i);
		const stop = addDays(start, 6);
		const t = sum(mh.days.filter((d) => d.date >= start && d.date <= stop));
		if (start < mh.first_snapshot && t.games === 0) continue;
		out.push({ label: start, games: t.games, won: t.won, pct: winPct(t) });
	}
	return out;
}

/** Best and worst buckets, ignoring ones with too few games to judge. */
export function extremes(buckets: Bucket[], minGames: number) {
	const ok = buckets.filter((b) => b.games >= minGames && b.pct !== null);
	if (ok.length < 2) return { best: null, worst: null };
	const sorted = [...ok].sort((a, b) => b.pct! - a.pct!);
	return { best: sorted[0], worst: sorted[sorted.length - 1] };
}

// ---------- hero drift ----------

export type HeroDrift = {
	hero: string;
	recentShare: number; // % of playtime in the window
	recentGames: number;
	recentWon: number;
	careerShare: number; // % of career playtime (from latest.json)
};

export function heroDrift(
	mh: ModeHistory,
	end: string,
	careerShares: Record<string, number>,
	days = 30,
	top = 6
): HeroDrift[] {
	const start = addDays(end, -(days - 1));
	const acc = new Map<string, HeroDelta>();
	let total = 0;
	for (const d of mh.days) {
		if (d.date < start || d.date > end || !d.heroes) continue;
		for (const [hero, h] of Object.entries(d.heroes)) {
			const a = acc.get(hero) ?? { games: 0, won: 0, time_sec: 0 };
			a.games += h.games;
			a.won += h.won;
			a.time_sec += h.time_sec;
			acc.set(hero, a);
			total += h.time_sec;
		}
	}
	return [...acc.entries()]
		.map(([hero, a]) => ({
			hero,
			recentShare: total ? (a.time_sec / total) * 100 : 0,
			recentGames: a.games,
			recentWon: a.won,
			careerShare: careerShares[hero] ?? 0
		}))
		.sort((a, b) => b.recentShare - a.recentShare)
		.slice(0, top);
}

// ---------- ranks ----------

// Low to high. Emerald is new to me: it's placed between Platinum and
// Diamond. If that's wrong, move it and every chart follows.
export const DIVISIONS = [
	'bronze',
	'silver',
	'gold',
	'platinum',
	'emerald',
	'diamond',
	'master',
	'grandmaster',
	'champion'
];

export const RANK_ROLES: RankRole[] = ['tank', 'damage', 'support', 'open'];
export const RANK_ROLE_LABEL: Record<RankRole, string> = {
	tank: 'Tank',
	damage: 'DPS',
	support: 'Support',
	open: 'Open'
};

/** Bronze 5 = 1, Bronze 1 = 5, Silver 5 = 6, ... null for unknown divisions. */
export function rankScore(r: RankLite | undefined | null): number | null {
	if (!r) return null;
	const i = DIVISIONS.indexOf(r.division.toLowerCase());
	if (i < 0) return null;
	return i * 5 + (6 - r.tier);
}

export function rankName(r: RankLite): string {
	return r.division[0].toUpperCase() + r.division.slice(1) + ' ' + r.tier;
}

export function scoreName(score: number): string {
	const i = Math.floor((score - 1) / 5);
	const tier = 6 - (score - i * 5);
	const div = DIVISIONS[i] ?? '?';
	return div[0].toUpperCase() + div.slice(1) + ' ' + tier;
}

/** Rank this many days ago (latest point on or before that date). */
export function rankAt(ranks: RankPoint[], date: string): RankPoint | undefined {
	let found: RankPoint | undefined;
	for (const r of ranks) if (r.date <= date) found = r;
	return found;
}

// ---------- weekly recap across players ----------

export type RecapLine = { label: string; who: string; detail: string };

export function weeklyRecap(
	h: History,
	mode: Mode,
	heroName: (slug: string) => string
): RecapLine[] {
	const end = lastPlayDay(h);
	const start = addDays(end, -6);
	const lines: RecapLine[] = [];

	const rows = h.players
		.map((p) => {
			const mh = p.modes[mode];
			if (!mh) return null;
			const t = windowTally(mh, end, 7);
			const heroes = new Map<string, number>();
			for (const d of mh.days) {
				if (d.date < start || !d.heroes) continue;
				for (const [hero, hd] of Object.entries(d.heroes))
					heroes.set(hero, (heroes.get(hero) ?? 0) + hd.time_sec);
			}
			const topHero = [...heroes.entries()].sort((a, b) => b[1] - a[1])[0];
			return { p, t, topHero };
		})
		.filter((r) => r !== null);

	const grinder = [...rows].sort((a, b) => b.t.games - a.t.games)[0];
	if (grinder && grinder.t.games > 0) {
		lines.push({
			label: 'Most games',
			who: grinder.p.username,
			detail: `${grinder.t.games} games`
		});
	}

	const hot = rows
		.filter((r) => r.t.games >= 5)
		.sort((a, b) => winPct(b.t)! - winPct(a.t)!)[0];
	if (hot) {
		lines.push({
			label: 'Best win rate',
			who: hot.p.username,
			detail: `${winPct(hot.t)!.toFixed(0)}% over ${hot.t.games} games`
		});
	}

	const oneTrick = rows
		.filter((r) => r.topHero && r.t.time_sec > 0)
		.map((r) => ({ r, share: (r.topHero![1] / r.t.time_sec) * 100 }))
		.sort((a, b) => b.share - a.share)[0];
	if (oneTrick && oneTrick.share >= 40) {
		lines.push({
			label: 'One-trick of the week',
			who: oneTrick.r.p.username,
			detail: `${oneTrick.share.toFixed(0)}% on ${heroName(oneTrick.r.topHero![0])}`
		});
	}

	// Biggest climb on any role over the week (comp ranks only).
	let climb: { who: string; role: RankRole; delta: number; now: RankLite } | null = null;
	for (const p of h.players) {
		const now = rankAt(p.ranks, h.generated);
		const then = rankAt(p.ranks, addDays(h.generated, -7));
		if (!now || !then || now.season !== then.season) continue;
		for (const role of RANK_ROLES) {
			const a = rankScore(then[role]);
			const b = rankScore(now[role]);
			if (a === null || b === null) continue;
			if (!climb || b - a > climb.delta) climb = { who: p.username, role, delta: b - a, now: now[role]! };
		}
	}
	if (climb && climb.delta > 0) {
		lines.push({
			label: 'Biggest climb',
			who: climb.who,
			detail: `+${climb.delta} ${climb.delta === 1 ? 'tier' : 'tiers'} on ${RANK_ROLE_LABEL[climb.role]}, now ${rankName(climb.now)}`
		});
	}

	return lines;
}

export function heroName(slug: string): string {
	return slug
		.split('-')
		.map((w) => w[0].toUpperCase() + w.slice(1))
		.join(' ');
}
