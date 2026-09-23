<script lang="ts">
	import type { PageData } from './$types';
	import type { Hero, Snapshot } from './+page';

	let { data }: { data: PageData } = $props();

	type Mode = 'quickplay' | 'competitive';
	type SortKey = keyof Hero;

	let mode = $state<Mode>('quickplay');
	let sortKey = $state<SortKey>('time_played_sec');
	let sortDesc = $state(true);

	const players = $derived(data.snapshots.filter((s: Snapshot) => s.gamemode === mode));
	const snapshotDate = $derived(data.snapshots[0]?.snapshot_date ?? '');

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
			const cmp = typeof av === 'number' && typeof bv === 'number' ? av - bv : String(av).localeCompare(String(bv));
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
				<button role="tab" class:active={mode === 'competitive'} onclick={() => (mode = 'competitive')}>
					Competitive
				</button>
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
				</div>
				<div class="totals">
					<div><b>{fmtTime(p.total_time_sec)}</b><small>played</small></div>
					<div><b>{p.total_games_played}</b><small>games</small></div>
					<div><b>{p.total_games_won}</b><small>won</small></div>
					<div><b>{pct(p.total_win_pct)}</b><small>win rate</small></div>
				</div>
			</div>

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
								<td class:good={h.win_pct >= 55 && h.games_played >= 5} class:bad={h.win_pct < 45 && h.games_played >= 5}>
									{pct(h.win_pct)}
								</td>
								<td>{h.elims_per_life.toFixed(2)}</td>
								<td>{h.deaths_per_10_min.toFixed(2)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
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
	}
	.toggle button.active {
		background: #f99e1a;
		color: #16171d;
	}
	.date {
		color: #888;
		font-size: 0.85rem;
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
		.totals {
			margin-left: 0;
			width: 100%;
			justify-content: space-between;
		}
	}
</style>