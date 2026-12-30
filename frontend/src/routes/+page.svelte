<script lang="ts">
	import type { PageData } from './$types';
	import type { Hero, Snapshot } from './+page';
	import { ROLE_LABELS, roleOf, type Role, type RoleFilter } from '$lib/roles';
	import { SvelteSet } from 'svelte/reactivity';
	import { onMount } from 'svelte';
	import {
		platform,
		platformOf,
		setPlatform,
		loadSavedPlatform,
		PLATFORMS,
		PLATFORM_LABELS
	} from '$lib/platform.svelte';

	let { data }: { data: PageData } = $props();

	type Mode = 'quickplay' | 'competitive';
	type SortKey = keyof Hero;

	const rankRoles = ['tank', 'damage', 'support', 'open'] as const;
	const rankLabel = { tank: 'Tank', damage: 'DPS', support: 'Support', open: 'Open' };
	const cap = (s: string) => s[0].toUpperCase() + s.slice(1);

	let mode = $state<Mode>('competitive');
	let role = $state<RoleFilter>('all');
	let sortKey = $state<SortKey>('time_played_sec');
	let sortDesc = $state(true);

	const roleFilters = Object.keys(ROLE_LABELS) as RoleFilter[];

	// Seasons anyone has comp games in, newest first. On day one of a new
	// season nobody does yet, so this opens on last season's final numbers.
	// PC and console never mix: every list below is filtered to this.
	const pf = $derived(platform.value);
	onMount(loadSavedPlatform);
	// Only offer the toggle once there's any PC data at all.
	const hasPC = $derived(data.snapshots.some((s: Snapshot) => platformOf(s) === 'pc'));
	const onPlatform = (r: Snapshot) => platformOf(r) === pf;

	const seasonList = $derived(
		data.seasons.seasons
			.map((x) => ({ ...x, rows: x.rows.filter(onPlatform) }))
			.filter((x) => x.rows.length > 0)
	);
	let pickedSeason = $state<number | null>(null);
	const archive = $derived(seasonList.find((x) => x.season === pickedSeason) ?? seasonList[0]);
	const season = $derived(archive?.season ?? data.seasons.current_season);
	const currentComp = $derived(archive?.rows ?? []);
	// "Hasn't played yet" only means something for the live season.
	const notPlayedYet = $derived(
		archive && !archive.final
			? data.snapshots
					.filter((s: Snapshot) => s.gamemode === 'quickplay' && onPlatform(s))
					.filter((s: Snapshot) => !currentComp.some((c) => c.battletag === s.battletag))
					.map((s: Snapshot) => s.username)
			: []
	);
	const source = $derived(
		mode === 'competitive'
			? currentComp
			: data.snapshots.filter((s: Snapshot) => s.gamemode === 'quickplay' && onPlatform(s))
	);

	// Per player: heroes narrowed to the selected role, plus totals recomputed
	// from those heroes so the header numbers match the table. On "all" we
	// keep the snapshot's own totals (they include time on unlisted heroes).
	const players = $derived(
		source
			// Older files can have "heroes": null; treat it as no heroes.
			.map((s: Snapshot) => (s.heroes ? s : { ...s, heroes: [] })).map((s: Snapshot) => {
			if (role === 'all') return s;

			const picked = s.heroes.filter((h) => roleOf(h.hero) === role);
			const time = picked.reduce((n, h) => n + h.time_played_sec, 0);
			const games = picked.reduce((n, h) => n + h.games_played, 0);
			const won = picked.reduce((n, h) => n + h.games_won, 0);

			return {
				...s,
				heroes: picked.map((h) => ({
					...h,
					playtime_share: time ? (h.time_played_sec / time) * 100 : 0
				})),
				total_time_sec: time,
				total_games_played: games,
				total_games_won: won,
				total_win_pct: games ? (won / games) * 100 : 0
			};
		})
	);
	const snapshotDate = $derived(
		data.snapshots.reduce((m, s) => (s.snapshot_date > m ? s.snapshot_date : m), '')
	);

	function setSort(key: SortKey) {
		if (sortKey === key) sortDesc = !sortDesc;
		else {
			sortKey = key;
			sortDesc = true;
		}
	}

	function sorted(heroes: Hero[]) {
		return [...heroes].sort((a, b) => {
			const av = a[sortKey];
			const bv = b[sortKey];
			const cmp =
				typeof av === 'number' && typeof bv === 'number'
					? av - bv
					: String(av).localeCompare(String(bv));
			return sortDesc ? -cmp : cmp;
		});
	}

	function fmtTime(sec: number) {
		const h = Math.floor(sec / 3600);
		const m = Math.floor((sec % 3600) / 60);
		return h > 0 ? `${h}h ${m}m` : `${m}m`;
	}

	function fmtHero(slug: string) {
		return slug
			.split('-')
			.map((w) => w[0].toUpperCase() + w.slice(1))
			.join(' ');
	}

	function pct(n: number) {
		return `${n.toFixed(1)}%`;
	}

	const allColumns: { key: SortKey; label: string }[] = [
		{ key: 'hero', label: 'Hero' },
		{ key: 'time_played_sec', label: 'Time' },
		{ key: 'playtime_share', label: 'Share' },
		{ key: 'games_played', label: 'Games' },
		{ key: 'games_won', label: 'Won' },
		{ key: 'win_pct', label: 'Win %' },
		{ key: 'elims_per_life', label: 'Elims/Life' },
		{ key: 'deaths_per_10_min', label: 'Deaths/10m' },
		{ key: 'damage_per_10_min', label: 'Dmg/10m' },
		{ key: 'healing_per_10_min', label: 'Heal/10m' },
		{ key: 'final_blows_per_10_min', label: 'FB/10m' },
		{ key: 'solo_kills_per_10_min', label: 'Solo/10m' }
	];

	const showHeal = $derived(role === 'all' || role === 'support');
	const columns = $derived(allColumns.filter((c) => c.key !== 'healing_per_10_min' || showHeal));

	// ?? 0 keeps an older latest.json (before a field existed) from crashing.
	const big = (v: number | undefined) => Math.round(v ?? 0).toLocaleString('en-US');
	const one = (v: number | undefined) => (v ?? 0).toFixed(1);
	// Time stats are seconds per 10 minutes; show them as m:ss. Blizzard
	// leaves some out for some heroes (Tracer has no on-fire time), so 0 is "-".
	const mmss = (v: number | undefined) => {
		if (!v) return '-';
		const sec = Math.round(v);
		return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}`;
	};

	type Stat = { label: string; value: (h: Hero) => string };
	const ROLE_STATS: Record<Role | 'other', { title: string; stats: Stat[] }> = {
		tank: {
			title: 'Tank stats',
			stats: [
				{ label: 'Damage / 10m', value: (h) => big(h.damage_per_10_min) },
				{ label: 'Elims / 10m', value: (h) => one(h.elims_per_10_min) },
				{ label: 'Deaths / 10m', value: (h) => one(h.deaths_per_10_min) },
				{ label: 'Elims per life', value: (h) => h.elims_per_life.toFixed(2) },
				{ label: 'Obj contest / 10m', value: (h) => mmss(h.obj_contest_per_10_min) },
				{ label: 'Obj time / 10m', value: (h) => mmss(h.obj_time_per_10_min) }
			]
		},
		damage: {
			title: 'DPS stats',
			stats: [
				{ label: 'Damage / 10m', value: (h) => big(h.damage_per_10_min) },
				{ label: 'Final blows / 10m', value: (h) => one(h.final_blows_per_10_min) },
				{ label: 'Solo kills / 10m', value: (h) => one(h.solo_kills_per_10_min) },
				{ label: 'Elims per life', value: (h) => h.elims_per_life.toFixed(2) },
				{ label: 'Accuracy', value: (h) => (h.weapon_accuracy ? `${h.weapon_accuracy.toFixed(0)}%` : '-') },
				{ label: 'On fire / 10m', value: (h) => mmss(h.on_fire_per_10_min) }
			]
		},
		support: {
			title: 'Support stats',
			stats: [
				{ label: 'Healing / 10m', value: (h) => big(h.healing_per_10_min) },
				{ label: 'Damage / 10m', value: (h) => big(h.damage_per_10_min) },
				{ label: 'Def. assists / 10m', value: (h) => one(h.def_assists_per_10_min) },
				{ label: 'Off. assists / 10m', value: (h) => one(h.off_assists_per_10_min) },
				{ label: 'Deaths / 10m', value: (h) => one(h.deaths_per_10_min) },
				{ label: 'Elims per life', value: (h) => h.elims_per_life.toFixed(2) }
			]
		},
		// Heroes not in roles.ts yet.
		other: {
			title: 'Stats',
			stats: [
				{ label: 'Damage / 10m', value: (h) => big(h.damage_per_10_min) },
				{ label: 'Elims / 10m', value: (h) => one(h.elims_per_10_min) },
				{ label: 'Deaths / 10m', value: (h) => one(h.deaths_per_10_min) },
				{ label: 'Elims per life', value: (h) => h.elims_per_life.toFixed(2) }
			]
		}
	};
	const statsFor = (hero: string) => ROLE_STATS[roleOf(hero) ?? 'other'];

	// The table's own stats, also shown in the panel so it has everything in
	// one place (handy on phones, where the table scrolls sideways).
	const TABLE_STATS: Stat[] = [
		{ label: 'Elims per life', value: (h) => h.elims_per_life.toFixed(2) },
		{ label: 'Deaths / 10m', value: (h) => one(h.deaths_per_10_min) },
		{ label: 'Damage / 10m', value: (h) => big(h.damage_per_10_min) },
		{ label: 'Healing / 10m', value: (h) => big(h.healing_per_10_min) },
		{ label: 'Final blows / 10m', value: (h) => one(h.final_blows_per_10_min) },
		{ label: 'Solo kills / 10m', value: (h) => one(h.solo_kills_per_10_min) }
	];
	// Table stats the role panel doesn't already list, so nothing shows twice
	// inside one panel. Healing follows the table's rule (All and Support only).
	const panelExtras = (hero: string) => {
		const have = new Set(statsFor(hero).stats.map((st) => st.label));
		return TABLE_STATS.filter(
			(st) => !have.has(st.label) && (st.label !== 'Healing / 10m' || showHeal)
		);
	};

	// Which hero rows are open, keyed by player + hero.
	const open = new SvelteSet<string>();
	function toggle(key: string) {
		if (open.has(key)) open.delete(key);
		else open.add(key);
	}
</script>

<svelte:head>
	<title>OW Stats</title>
</svelte:head>

<main>
	<header>
		<a href="/trends/" style="color:#f99e1a; text-decoration:none; font-weight:600">Trends →</a>
		<h1>Overwatch Stats</h1>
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
				<button role="tab" class:active={mode === 'quickplay'} onclick={() => (mode = 'quickplay')}>
					Quick Play
				</button>
				<button
					role="tab"
					class:active={mode === 'competitive'}
					onclick={() => (mode = 'competitive')}
				>
					Competitive
				</button>
			</div>
			{#if mode === 'competitive' && seasonList.length}
				<select
					class="season-select"
					aria-label="Season"
					value={season}
					onchange={(e) => (pickedSeason = Number(e.currentTarget.value))}
				>
					{#each seasonList as x (x.season)}
						<option value={x.season}>Season {x.season}{x.final ? '' : ' (live)'}</option>
					{/each}
				</select>
			{/if}
			<div class="toggle" role="tablist">
				{#each roleFilters as r (r)}
					<button role="tab" class:active={role === r} onclick={() => (role = r)}>
						{ROLE_LABELS[r]}
					</button>
				{/each}
			</div>
			<span class="date">snapshot {snapshotDate}</span>
		</div>
	</header>
	{#if mode === 'competitive' && notPlayedYet.length}
		<p class="not-yet">No Season {season} games yet: {notPlayedYet.join(', ')}</p>
	{/if}
	{#each players as p (p.battletag)}
		<section class="player">
			<div class="profile">
				<img src={p.avatar} alt="" width="64" height="64" />
				<div>
					<h2>{p.username} <span class="tag">#{p.battletag.split('-')[1]}</span></h2>
					<p class="title">{p.title} · Endorsement {p.endorsement}</p>
					{#if p.ranks}
						<div class="ranks">
							{#each rankRoles as r (r)}
								{@const rk = p.ranks[r]}
								{#if rk && (role === 'all' || role === r)}
									<div class="rank" title="Season {p.ranks.season}">
										<img class="rank-icon" src={rk.rank_icon} alt="" />
										<div class="rank-text">
											<span class="rank-role">{rankLabel[r]}</span>
											<span class="rank-div">{cap(rk.division)} {rk.tier}</span>
										</div>
									</div>
								{/if}
							{/each}
						</div>
					{/if}
				</div>
				<div class="totals">
					<div><b>{fmtTime(p.total_time_sec)}</b><small>played</small></div>
					<div><b>{p.total_games_played}</b><small>games</small></div>
					<div><b>{p.total_games_won}</b><small>won</small></div>
					<div><b>{pct(p.total_win_pct)}</b><small>win rate</small></div>
				</div>
			</div>

			{#if p.heroes.length === 0}
				<p class="empty">
					{role === 'all'
						? 'No hero with 5+ minutes played yet.'
						: `No ${ROLE_LABELS[role].toLowerCase()} time in ${mode === 'competitive' ? 'comp' : 'quick play'} yet.`}
				</p>
			{:else}
				<div class="table-wrap">
					<table>
						<thead>
							<tr>
								{#each columns as c (c.key)}
									<th class:sorted={sortKey === c.key} onclick={() => setSort(c.key)}>
										{c.label}
										{#if sortKey === c.key}{sortDesc ? ' ▼' : ' ▲'}{/if}
									</th>
								{/each}
							</tr>
						</thead>
						<tbody>
							{#each sorted(p.heroes) as h (h.hero)}
								{@const key = `${p.battletag}|${h.hero}`}
								{@const isOpen = open.has(key)}
								<tr class="hero-row" class:open={isOpen} onclick={() => toggle(key)}>
									<td class="hero">
										<button
											class="expand"
											aria-expanded={isOpen}
											onclick={(e) => {
												e.stopPropagation();
												toggle(key);
											}}
										>
											<span class="chev" aria-hidden="true">▸</span>{fmtHero(h.hero)}
										</button>
									</td>
									<td>{fmtTime(h.time_played_sec)}</td>
									<td>
										<div class="bar-cell">
											<span class="bar" style="width: {h.playtime_share}%"></span>
											<span>{pct(h.playtime_share)}</span>
										</div>
									</td>
									<td>{h.games_played}</td>
									<td>{h.games_won}</td>
									<td
										class:good={h.win_pct >= 55 && h.games_played >= 5}
										class:bad={h.win_pct < 45 && h.games_played >= 5}
									>
										{pct(h.win_pct)}
									</td>
									<td>{h.elims_per_life.toFixed(2)}</td>
									<td>{h.deaths_per_10_min.toFixed(2)}</td>
									<td>{big(h.damage_per_10_min)}</td>
									{#if showHeal}<td>{big(h.healing_per_10_min)}</td>{/if}
									<td>{one(h.final_blows_per_10_min)}</td>
									<td>{one(h.solo_kills_per_10_min)}</td>
								</tr>
								{#if isOpen}
									{@const rs = statsFor(h.hero)}
									<tr class="detail">
										<td colspan={columns.length}>
											<div class="detail-inner">
												<span class="detail-title">{rs.title}</span>
												<dl class="stat-grid">
													<div>
														<dt>Record</dt>
														<dd>{h.games_won}-{h.games_played - h.games_won}</dd>
													</div>
													{#each rs.stats as st (st.label)}
														<div>
															<dt>{st.label}</dt>
															<dd>{st.value(h)}</dd>
														</div>
													{/each}
													{#each panelExtras(h.hero) as st (st.label)}
														<div>
															<dt>{st.label}</dt>
															<dd>{st.value(h)}</dd>
														</div>
													{/each}
												</dl>
											</div>
										</td>
									</tr>
								{/if}
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</section>
	{/each}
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
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 24px;
	}
	h1 {
		margin: 0;
		font-size: 1.6rem;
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

	.ranks {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		margin-top: 8px;
	}
	.rank {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.rank-icon {
		display: block;
		width: 28px;
		height: 28px;
		flex-shrink: 0;
	}
	.rank-text {
		display: flex;
		flex-direction: column;
		line-height: 1.15;
	}
	.rank-role {
		font-size: 0.65rem;
		color: #888;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.rank-div {
		font-size: 0.85rem;
		font-weight: 600;
	}
	.player {
		background: #1f2027;
		border: 1px solid #2c2d36;
		border-radius: 12px;
		margin-bottom: 24px;
		overflow: hidden;
	}
	.not-yet {
		color: #888;
		font-size: 0.85rem;
		margin: 0 0 16px;
	}
	.profile {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 16px;
		padding: 16px;
		border-bottom: 1px solid #2c2d36;
	}
	.profile img {
		border-radius: 8px;
	}
	.season-select {
		appearance: none;
		background: #23242c
			url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='8' viewBox='0 0 12 8'%3E%3Cpath d='M1 1l5 5 5-5' fill='none' stroke='%23aaa' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E")
			no-repeat right 12px center;
		color: #e6e6ea;
		border: 0;
		border-radius: 8px;
		padding: 9px 34px 9px 14px;
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}
	.season-select:focus-visible {
		outline: 2px solid #f99e1a;
		outline-offset: 2px;
	}
	.season-select option {
		background: #23242c;
		color: #e6e6ea;
	}
	h2 {
		margin: 0;
		font-size: 1.2rem;
	}
	.tag {
		color: #777;
		font-weight: 400;
		font-size: 0.9rem;
	}
	.title {
		margin: 2px 0 0;
		color: #999;
		font-size: 0.85rem;
	}
	.totals {
		margin-left: auto;
		display: flex;
		gap: 20px;
	}
	.totals div {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
	}
	.totals b {
		font-size: 1.1rem;
	}
	.totals small {
		color: #888;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.empty {
		margin: 0;
		padding: 16px;
		color: #888;
		font-size: 0.9rem;
	}
	.table-wrap {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.9rem;
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		padding: 8px 9px;
		text-align: right;
		white-space: nowrap;
	}
	th:first-child,
	td:first-child {
		text-align: left;
	}
	th {
		background: #23242c;
		color: #aaa;
		font-weight: 600;
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		cursor: pointer;
		user-select: none;
	}
	th.sorted {
		color: #f99e1a;
	}

	th:first-child,
	td.hero {
		position: sticky;
		left: 0;
		z-index: 1;
	}
	th:first-child {
		background: #23242c;
	}
	td.hero {
		background: #1f2027;
		font-weight: 600;
	}
	tr.hero-row {
		cursor: pointer;
		border-top: 1px solid #2a2b33;
	}
	tr.hero-row:hover td,
	tr.hero-row.open td {
		background: #25262e;
	}
	.expand {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: none;
		border: 0;
		padding: 0;
		color: inherit;
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}
	.expand:focus-visible {
		outline: 2px solid #f99e1a;
		outline-offset: 2px;
		border-radius: 3px;
	}
	.chev {
		color: #888;
		font-size: 0.7rem;
		transition: transform 0.15s;
	}
	tr.open .chev {
		transform: rotate(90deg);
		color: #f99e1a;
	}
	tr.detail td {
		background: #1a1b22;
		padding: 0;
		text-align: left;
		white-space: normal;
	}
	/* Sticky + capped to the screen, so the panel stays in view on phones
	   even when the table is scrolled sideways. */
	.detail-inner {
		position: sticky;
		left: 0;
		max-width: min(100%, calc(100vw - 26px));
		box-sizing: border-box;
		padding: 10px 14px 14px 30px;
		border-left: 3px solid #f99e1a;
	}
	.detail-title {
		display: block;
		color: #888;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		margin-bottom: 8px;
	}
	.stat-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
		gap: 10px 16px;
		margin: 0;
	}
	.stat-grid dt {
		color: #999;
		font-size: 0.72rem;
	}
	.stat-grid dd {
		margin: 2px 0 0;
		font-weight: 600;
		font-size: 1rem;
	}
	.bar-cell {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 8px;
		min-width: 120px;
	}
	.bar {
		display: inline-block;
		height: 8px;
		max-width: 80px;
		background: #f99e1a;
		border-radius: 4px;
	}
	.good {
		color: #5fd38d;
	}
	.bad {
		color: #f26b6b;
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
			flex-direction: column;
			align-items: stretch;
			gap: 8px;
		}
		.toggle {
			display: flex;
		}
		.toggle button {
			flex: 1;
			padding: 8px 6px;
		}
		.date {
			align-self: flex-end;
			font-size: 0.75rem;
		}
		.totals {
			margin-left: 0;
			width: 100%;
			justify-content: space-between;
		}
		th,
		td {
			padding: 8px;
		}
	}
</style>
