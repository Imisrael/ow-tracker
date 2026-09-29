<script lang="ts">
	import type { PageData } from './$types';
	import type { Hero, Snapshot } from './+page';
	import { ROLE_LABELS, roleOf, type RoleFilter } from '$lib/roles';

	let { data }: { data: PageData } = $props();

	type Mode = 'quickplay' | 'competitive';
	type SortKey = keyof Hero;

	const rankRoles = ['tank', 'damage', 'support', 'open'] as const;
	const rankLabel = { tank: 'Tank', damage: 'DPS', support: 'Support', open: 'Open' };
	const cap = (s: string) => s[0].toUpperCase() + s.slice(1);

	let mode = $state<Mode>('quickplay');
	let role = $state<RoleFilter>('all');
	let sortKey = $state<SortKey>('time_played_sec');
	let sortDesc = $state(true);

	const roleFilters = Object.keys(ROLE_LABELS) as RoleFilter[];

	const season = $derived(data.snapshots.find((s: Snapshot) => s.ranks?.season)?.ranks?.season);

	// Per player: heroes narrowed to the selected role, plus totals recomputed
	// from those heroes so the header numbers match the table. On "all" we
	// keep the snapshot's own totals (they include time on unlisted heroes).
	const players = $derived(
		data.snapshots
			.filter((s: Snapshot) => s.gamemode === mode)
			.map((s: Snapshot) => {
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

	const columns: { key: SortKey; label: string }[] = [
		{ key: 'hero', label: 'Hero' },
		{ key: 'time_played_sec', label: 'Time' },
		{ key: 'playtime_share', label: 'Share' },
		{ key: 'games_played', label: 'Games' },
		{ key: 'games_won', label: 'Won' },
		{ key: 'win_pct', label: 'Win %' },
		{ key: 'elims_per_life', label: 'Elims/Life' },
		{ key: 'deaths_per_10_min', label: 'Deaths/10m' }
	];
</script>

<svelte:head>
	<title>OW Stats</title>
</svelte:head>

<main>
	<header>
		<h1>Overwatch Stats</h1>
		<div class="controls">
			<div class="toggle" role="tablist">
				<button role="tab" class:active={mode === 'quickplay'} onclick={() => (mode = 'quickplay')}>
					Quick Play
				</button>
				<button
					role="tab"
					class:active={mode === 'competitive'}
					onclick={() => (mode = 'competitive')}
				>
					{season ? `Season ${season}` : 'Competitive'}
				</button>
			</div>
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
				<p class="empty">No {ROLE_LABELS[role].toLowerCase()} time in {mode}.</p>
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
								<tr>
									<td class="hero">{fmtHero(h.hero)}</td>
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
								</tr>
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
		padding: 8px 12px;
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
	}
	tbody tr:nth-child(even) td.hero {
		background: #1a1b22;
	}
	tbody tr:nth-child(even) {
		background: #1a1b22;
	}
	td.hero {
		font-weight: 600;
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
