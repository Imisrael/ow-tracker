<script lang="ts">
	import type { PageData } from './$types';
	import LineChart from '$lib/charts/LineChart.svelte';
	import Calendar from '$lib/charts/Calendar.svelte';
	import Bests from '$lib/Bests.svelte';
	import { onMount } from 'svelte';
	import {
		platform,
		platformOf,
		setPlatform,
		loadSavedPlatform,
		PLATFORMS,
		PLATFORM_LABELS
	} from '$lib/platform.svelte';
	import {
		type Mode,
		type RankRole,
		lastPlayDay,
		windowTally,
		winPct,
		calendar,
		streaks,
		rollingForm,
		byWeekday,
		byWeek,
		extremes,
		heroDrift,
		heroName,
		fmtDate,
		addDays,
		dateRange,
		rankScore,
		rankName,
		scoreName,
		DIVISIONS,
		RANK_ROLES,
		RANK_ROLE_LABEL,
		weeklyRecap
	} from '$lib/history';

	let { data }: { data: PageData } = $props();

	// PC and console never mix: history, recap, bests and career numbers are
	// all limited to the selected platform.
	const pf = $derived(platform.value);
	onMount(loadSavedPlatform);
	const hasPC = $derived(data.history.players.some((p) => platformOf(p) === 'pc'));
	const h = $derived({
		...data.history,
		players: data.history.players.filter((p) => platformOf(p) === pf)
	});
	const end = $derived(lastPlayDay(h));

	let mode = $state<Mode>('competitive');
	let selected = $state<string>('');
	const player = $derived(h.players.find((p) => p.battletag === selected) ?? h.players[0]);
	const mh = $derived(player?.modes[mode]);

	// Career numbers come from latest.json (same source as the main page).
	const career = $derived(
		data.latest.find(
			(r) => r.battletag === player?.battletag && r.gamemode === mode && platformOf(r) === pf
		)
	);
	const careerPct = $derived(career ? winPct({ games: career.total_games_played, won: career.total_games_won }) : null);
	const careerShares = $derived(
		Object.fromEntries((career?.heroes ?? []).map((x) => [x.hero, x.playtime_share]))
	);

	const recap = $derived(weeklyRecap(h, mode, heroName));

	const last7 = $derived(mh ? windowTally(mh, end, 7) : null);
	const last30 = $derived(mh ? windowTally(mh, end, 30) : null);

	const cells = $derived(mh ? calendar(mh, end) : []);
	const streak = $derived(streaks(cells));

	const form = $derived(mh ? rollingForm(mh, end) : []);
	const formVals = $derived(form.map((f) => f.pct));
	const formMin = $derived(Math.min(30, ...formVals.filter((v) => v !== null).map((v) => Math.floor(v! / 10) * 10)));
	const formMax = $derived(Math.max(70, ...formVals.filter((v) => v !== null).map((v) => Math.ceil(v! / 10) * 10)));

	const weekdays = $derived(mh ? byWeekday(mh) : []);
	const weeks = $derived(mh ? byWeek(mh, end) : []);
	const MIN_DAY = 10;
	const MIN_WEEK = 10;
	const dayX = $derived(extremes(weekdays, MIN_DAY));
	const weekX = $derived(extremes(weeks, MIN_WEEK));

	const drift = $derived(mh ? heroDrift(mh, end, careerShares) : []);

	// ---- ranks ----
	const ROLE_COLOR: Record<RankRole, string> = {
		tank: '#338ced',
		damage: '#e76624',
		support: '#00a888',
		open: '#d28e05'
	};
	const ranks = $derived(player?.ranks ?? []);
	const rankDates = $derived(ranks.length ? dateRange(ranks[0].date, ranks[ranks.length - 1].date) : []);
	// A missed fetch means no snapshot, not no rank: carry the last known rank
	// across those days so the lines don't break. (An unplaced role still
	// breaks, because that snapshot exists and says null.)
	const rankByDate = $derived.by(() => {
		const known = new Map(ranks.map((r) => [r.date, r]));
		const filled = new Map<string, (typeof ranks)[number]>();
		let last: (typeof ranks)[number] | undefined;
		for (const d of rankDates) {
			last = known.get(d) ?? last;
			if (last) filled.set(d, last);
		}
		return filled;
	});
	const rankSeries = $derived(
		RANK_ROLES.map((role) => ({
			name: RANK_ROLE_LABEL[role],
			color: ROLE_COLOR[role],
			values: rankDates.map((d) => rankScore(rankByDate.get(d)?.[role]))
		})).filter((s) => s.values.some((v) => v !== null))
	);
	const rankScores = $derived(rankSeries.flatMap((s) => s.values).filter((v) => v !== null) as number[]);
	// Show whole divisions around the data.
	const rankMin = $derived(rankScores.length ? Math.floor((Math.min(...rankScores) - 1) / 5) * 5 : 0);
	const rankMax = $derived(rankScores.length ? Math.ceil(Math.max(...rankScores) / 5) * 5 : 5);
	const rankTicks = $derived(
		DIVISIONS.map((d, i) => ({ value: i * 5, label: d[0].toUpperCase() + d.slice(1) }))
			.filter((t) => t.value >= rankMin && t.value < rankMax)
			// Tier 3 = the middle of each division's band.
			.map((t) => ({ value: t.value + 3, label: t.label }))
	);
	const seasonMarkers = $derived(
		ranks
			.filter((r, i) => i > 0 && r.season !== ranks[i - 1].season)
			.map((r) => ({ date: r.date, label: `S${r.season}` }))
	);
	const currentRank = $derived(ranks[ranks.length - 1]);
	const peaks = $derived.by(() => {
		if (!currentRank) return [];
		const season = ranks.filter((r) => r.season === currentRank.season);
		return RANK_ROLES.map((role) => {
			let best: number | null = null;
			for (const r of season) {
				const s = rankScore(r[role]);
				if (s !== null && (best === null || s > best)) best = s;
			}
			return { role, now: currentRank[role], peak: best };
		}).filter((p) => p.now || p.peak !== null);
	});

	// ---- formatting ----
	const pct = (v: number | null) => (v === null ? 'n/a' : `${v.toFixed(1)}%`);
	function hours(sec: number) {
		const hh = Math.floor(sec / 3600);
		const mm = Math.floor((sec % 3600) / 60);
		return hh ? `${hh}h ${mm}m` : `${mm}m`;
	}
	function delta(a: number | null, b: number | null) {
		if (a === null || b === null) return null;
		return a - b;
	}
	const weekLabel = (start: string) => `${fmtDate(start)} to ${fmtDate(addDays(start, 6))}`;
</script>

<svelte:head>
	<title>OW Trends</title>
</svelte:head>

<main>
	<header>
		<div>
			<a class="back" href="/">← Stats</a>
			<h1>Trends</h1>
		</div>
		<div class="controls">
			{#if hasPC}
				<div class="toggle" role="tablist" aria-label="Platform">
					{#each PLATFORMS as pl (pl)}
						<button role="tab" class:active={pf === pl} onclick={() => setPlatform(pl)}>
							{PLATFORM_LABELS[pl]}
						</button>
					{/each}
				</div>
			{/if}
			<div class="toggle" role="tablist">
				<button role="tab" class:active={mode === 'quickplay'} onclick={() => (mode = 'quickplay')}>Quick Play</button>
				<button role="tab" class:active={mode === 'competitive'} onclick={() => (mode = 'competitive')}>Competitive</button>
			</div>
			<span class="date">through {fmtDate(end)}</span>
		</div>
	</header>

	{#if recap.length}
		<section class="card recap">
			<h2>This week</h2>
			<div class="recap-grid">
				{#each recap as r (r.label)}
					<div>
						<small>{r.label}</small>
						<b>{r.who}</b>
						<span>{r.detail}</span>
					</div>
				{/each}
			</div>
		</section>
	{/if}
	<Bests {mode} platform={pf} latest={data.latest} seasons={data.seasons} />
	<nav class="players">
		{#each h.players as p (p.battletag)}
			<button class:active={p.battletag === player?.battletag} onclick={() => (selected = p.battletag)}>
				{#if p.avatar}<img src={p.avatar} alt="" width="28" height="28" />{/if}
				{p.username}
			</button>
		{/each}
	</nav>

	{#if !mh}
		<p class="empty">No {mode} history for {player?.username} yet.</p>
	{:else}
		<section class="card">
			<h2>Form</h2>
			<div class="tiles">
				{#each [{ label: 'Last 7 days', t: last7 }, { label: 'Last 30 days', t: last30 }] as w (w.label)}
					{@const p = w.t ? winPct(w.t) : null}
					{@const d = delta(p, careerPct)}
					<div class="tile">
						<small>{w.label}</small>
						<b>{pct(p)}</b>
						<span>
							{w.t?.games ?? 0} games · {hours(w.t?.time_sec ?? 0)}
						</span>
						{#if d !== null && (w.t?.games ?? 0) >= 5}
							<span class:good={d > 0} class:bad={d < 0}>
								{d > 0 ? '▲' : d < 0 ? '▼' : '='}
								{Math.abs(d).toFixed(1)} pts vs career
							</span>
						{/if}
					</div>
				{/each}
				<div class="tile">
					<small>Career</small>
					<b>{pct(careerPct)}</b>
					<span>{career?.total_games_played ?? 0} games · {hours(career?.total_time_sec ?? 0)}</span>
				</div>
			</div>

			<h3>Win rate, rolling 7 days</h3>
			<LineChart
				label="Rolling 7-day win rate"
				dates={form.map((f) => f.date)}
				series={[{ name: 'Win %', color: '#f99e1a', values: formVals }]}
				yMin={formMin}
				yMax={formMax}
				yTicks={[formMin, (formMin + formMax) / 2, formMax].map((v) => ({ value: v, label: `${v}%` }))}
				reference={careerPct !== null ? { value: careerPct, label: 'career' } : null}
				fmt={(v) => `${v.toFixed(1)}%`}
				extra={(i) => `${form[i].games} games in window${form[i].pct === null ? ' (needs 5)' : ''}`}
			/>
		</section>

		<section class="card">
			<h2>Activity</h2>
			<div class="tiles">
				<div class="tile"><small>Current streak</small><b>{streak.currentDays}</b><span>days in a row</span></div>
				<div class="tile"><small>Longest streak</small><b>{streak.longestDays}</b><span>days in a row</span></div>
				<div class="tile">
					<small>Longest heater</small><b>{streak.longestWinning}</b><span>winning days in a row</span>
				</div>
			</div>
			<Calendar {cells} />
		</section>

		<div class="two">
			<section class="card">
				<h2>By weekday</h2>
				<table>
					<thead><tr><th>Day</th><th>Games</th><th>W-L</th><th>Win %</th></tr></thead>
					<tbody>
						{#each weekdays as w (w.label)}
							<tr class:thin={w.games < MIN_DAY}>
								<td>
									{w.label}
									{#if w === dayX.best}<em class="chip good">best</em>{/if}
									{#if w === dayX.worst}<em class="chip bad">worst</em>{/if}
								</td>
								<td>{w.games}</td>
								<td>{w.won}-{w.games - w.won}</td>
								<td>{pct(w.pct)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
				<p class="note">Days with fewer than {MIN_DAY} games are greyed out and can't be best or worst.</p>
			</section>

			<section class="card">
				<h2>By week</h2>
				<table>
					<thead><tr><th>Week</th><th>Games</th><th>W-L</th><th>Win %</th></tr></thead>
					<tbody>
						{#each [...weeks].reverse() as w (w.label)}
							<tr class:thin={w.games < MIN_WEEK}>
								<td>
									{weekLabel(w.label)}
									{#if w === weekX.best}<em class="chip good">best</em>{/if}
									{#if w === weekX.worst}<em class="chip bad">worst</em>{/if}
								</td>
								<td>{w.games}</td>
								<td>{w.won}-{w.games - w.won}</td>
								<td>{pct(w.pct)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</section>
		</div>

		<section class="card">
			<h2>Hero pool, last 30 days</h2>
			{#if drift.length === 0}
				<p class="empty">Nothing played in the last 30 days.</p>
			{:else}
				<table>
					<thead>
						<tr><th>Hero</th><th>Last 30d</th><th>Career</th><th>W-L (30d)</th></tr>
					</thead>
					<tbody>
						{#each drift as d (d.hero)}
							<tr>
								<td class="hero">{heroName(d.hero)}</td>
								<td>
									<div class="bar-cell">
										<span class="bar" style="width: {d.recentShare * 0.8}px"></span>
										{d.recentShare.toFixed(1)}%
									</div>
								</td>
								<td class="muted">
									{d.careerShare ? `${d.careerShare.toFixed(1)}%` : 'new'}
									{#if d.careerShare && d.recentShare - d.careerShare >= 10}
	<em class="chip" title="Playing this way more than usual lately">
		▲ {(d.recentShare - d.careerShare).toFixed(0)} pts
	</em>
{/if}
								</td>
								<td>{d.recentWon}-{d.recentGames - d.recentWon}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{/if}
		</section>
	{/if}

	<section class="card">
		<h2>Rank history</h2>
		{#if rankSeries.length === 0}
			<p class="empty">{player?.username} hasn't placed in any role yet.</p>
		{:else}
			<div class="tiles">
				{#each peaks as p (p.role)}
					<div class="tile">
						<small>{RANK_ROLE_LABEL[p.role]}</small>
						<b>{p.now ? rankName(p.now) : 'Unplaced'}</b>
						{#if p.peak !== null}<span>Season peak: {scoreName(p.peak)}</span>{/if}
					</div>
				{/each}
			</div>
			<LineChart
				label="Rank per role over time"
				dates={rankDates}
				series={rankSeries}
				yMin={rankMin}
				yMax={rankMax}
				yTicks={rankTicks}
				markers={seasonMarkers}
				height={240}
				fmt={(v) => scoreName(v)}
			/>
		{/if}
	</section>
</main>

<style>
	:global(body) {
		margin: 0;
		background: #16171d;
		color: #e6e6ea;
		font-family: system-ui, sans-serif;
	}
	main {
		max-width: 1100px;
		margin: 0 auto;
		padding: 24px 16px 64px;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 20px;
	}
	h1 {
		margin: 2px 0 0;
		font-size: 1.6rem;
	}
	h2 {
		margin: 0 0 12px;
		font-size: 1rem;
	}
	h3 {
		margin: 20px 0 8px;
		font-size: 0.8rem;
		color: #aaa;
		font-weight: 600;
	}
	.back {
		color: #aaa;
		text-decoration: none;
		font-size: 0.85rem;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 12px;
	}
	.toggle {
		display: inline-flex;
		background: #23242c;
		border-radius: 8px;
		padding: 3px;
	}
	.toggle button {
		border: 0;
		background: transparent;
		color: #aaa;
		padding: 6px 14px;
		border-radius: 6px;
		cursor: pointer;
		font-weight: 600;
		white-space: nowrap;
	}
	.toggle button.active {
		background: #f99e1a;
		color: #16171d;
	}
	.date {
		color: #888;
		font-size: 0.85rem;
		white-space: nowrap;
	}
	.card {
		background: #1f2027;
		border: 1px solid #2c2d36;
		border-radius: 12px;
		padding: 16px;
		margin-bottom: 16px;
		min-width: 0;
	}
	.recap-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
		gap: 12px;
	}
	.recap-grid div,
	.tile {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.recap-grid small,
	.tile small {
		color: #888;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.recap-grid b,
	.tile b {
		font-size: 1.15rem;
	}
	.recap-grid span,
	.tile span {
		color: #aaa;
		font-size: 0.8rem;
	}
	.players {
		display: flex;
		gap: 8px;
		overflow-x: auto;
		margin-bottom: 16px;
		padding-bottom: 4px;
		mask-image: linear-gradient(to right, #000 85%, transparent);
	}
	.players button {
		display: flex;
		align-items: center;
		flex-shrink: 0;
		gap: 8px;
		background: #1f2027;
		border: 1px solid #2c2d36;
		color: #ccc;
		border-radius: 999px;
		padding: 4px 14px 4px 4px;
		cursor: pointer;
		font-weight: 600;
		white-space: nowrap;
	}
	.players button.active {
		border-color: #f99e1a;
		color: #fff;
	}
	.players img {
		border-radius: 50%;
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 16px;
		margin-bottom: 16px;
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
	}
	.two .card {
		margin-bottom: 16px;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.85rem;
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		padding: 6px 8px;
		text-align: right;
		white-space: nowrap;
	}
	th:first-child,
	td:first-child {
		text-align: left;
	}
	th {
		color: #888;
		font-weight: 600;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		border-bottom: 1px solid #2c2d36;
	}
	tbody tr:nth-child(even) {
		background: #1a1b22;
	}
	tr.thin td {
		color: #666;
	}
	td.hero {
		font-weight: 600;
	}
	.muted {
		color: #999;
	}
	.bar-cell {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 8px;
	}
	.bar {
		display: inline-block;
		height: 8px;
		background: #f99e1a;
		border-radius: 4px;
	}
	.chip {
		font-style: normal;
		font-size: 0.65rem;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		margin-left: 6px;
		padding: 1px 6px;
		border-radius: 999px;
		background: #2a2b33;
		color: #ccc;
	}
	.chip.good,
	.good {
		color: #5fd38d;
	}
	.chip.bad,
	.bad {
		color: #f26b6b;
	}
	.note,
	.empty {
		color: #888;
		font-size: 0.8rem;
		margin: 8px 0 0;
	}
	@media (max-width: 760px) {
		.two {
			grid-template-columns: 1fr;
			gap: 0;
		}
	}
	@media (max-width: 640px) {
		main {
			padding: 16px 12px 48px;
		}
		header {
			flex-direction: column;
			align-items: stretch;
		}
		.controls {
			justify-content: space-between;
		}
		th,
		td {
			padding: 6px 4px;
		}
	}
</style>
