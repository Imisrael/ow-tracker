<script lang="ts">
	import type { Snapshot } from '../routes/+page';
	import { crowns, heroDuels, MIN_SEC, MIN_GAMES_FOR_WINPCT, type Seasons } from '$lib/bests';
	import { heroName } from '$lib/history';
	import { platformOf, type Platform } from '$lib/platform.svelte';

	let {
		mode,
		platform,
		latest,
		seasons
	}: {
		mode: 'quickplay' | 'competitive';
		platform: Platform;
		latest: Snapshot[];
		seasons: Seasons;
	} = $props();

	const onPlatform = (r: Snapshot) => platformOf(r) === platform;

	// Seasons anyone has played, newest first. On day one of a new season
	// nobody has, so the newest entry is still last season's final numbers.
	const available = $derived(
		seasons.seasons
			.map((s) => ({ ...s, rows: s.rows.filter(onPlatform) }))
			.filter((s) => s.rows.length > 0)
	);
	let picked = $state<number | null>(null);
	const archive = $derived(available.find((s) => s.season === picked) ?? available[0]);

	const rows = $derived(
		mode === 'competitive'
			? (archive?.rows ?? [])
			: latest.filter((r) => r.gamemode === 'quickplay' && onPlatform(r))
	);
	const title = $derived(
		mode !== 'competitive'
			? 'All-time bests (Quick Play)'
			: archive
				? `Season ${archive.season} bests${archive.final ? ' (final)' : ' so far'}`
				: 'Season bests'
	);

	const crownList = $derived(crowns(rows).filter((c) => c.best));
	const duels = $derived(heroDuels(rows));
</script>

<section class="card">
	<div class="head">
		<h2>{title}</h2>
		{#if mode === 'competitive' && available.length > 1}
			<div class="seasons" role="tablist">
				{#each available as a (a.season)}
					<button
						role="tab"
						class:active={a.season === archive?.season}
						onclick={() => (picked = a.season)}
					>
						S{a.season}{a.final ? '' : ' (live)'}
					</button>
				{/each}
			</div>
		{/if}
	</div>

	{#if crownList.length === 0}
		<p class="note">Nobody has {MIN_SEC / 60}+ minutes on a hero yet.</p>
	{:else}
		<div class="crowns">
			{#each crownList as c (c.label)}
				<div class="crown">
					<small>{c.label}</small>
					<b>{c.best!.username}</b>
					<span class="what">{heroName(c.best!.hero)} · <strong>{c.fmt(c.best!.value)}</strong></span>
					{#if c.runnerUp}
						<span class="runner">2nd: {c.runnerUp.username}, {heroName(c.runnerUp.hero)} {c.fmt(c.runnerUp.value)}</span>
					{/if}
				</div>
			{/each}
		</div>
	{/if}

	{#if duels.length}
		<h3>Who's best on each hero</h3>
		<div class="table-wrap">
			<table>
				<thead>
					<tr><th>Hero</th><th>Best</th><th>Stat</th><th>Win %</th><th>Then</th></tr>
				</thead>
				<tbody>
					{#each duels as d (d.hero)}
						{@const top = d.ranked[0]}
						<tr>
							<td class="hero">{heroName(d.hero)}</td>
							<td class="who">{top.username}</td>
							<td>
								{d.fmt(top.value)} <span class="metric">{d.metric.replace(' / 10m', '/10m')}</span>
							</td>
							<td>{top.winPct.toFixed(0)}% <span class="metric">({top.games})</span></td>
							<td class="rest">
								{d.ranked
									.slice(1)
									.map((e) => `${e.username} ${d.fmt(e.value)}`)
									.join(', ')}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}

	<p class="note">
		Only heroes with {MIN_SEC / 60}+ minutes count. Win rate also needs {MIN_GAMES_FOR_WINPCT}+ games.
		Supports are ranked by healing, everyone else by damage.
	</p>
</section>

<style>
	.card {
		background: #1f2027;
		border: 1px solid #2c2d36;
		border-radius: 12px;
		padding: 16px;
		margin-bottom: 16px;
		min-width: 0;
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 12px;
	}
	h2 {
		margin: 0;
		font-size: 1rem;
	}
	.seasons {
		display: flex;
		gap: 4px;
		background: #23242c;
		border-radius: 8px;
		padding: 3px;
		overflow-x: auto;
	}
	.seasons button {
		flex-shrink: 0;
		border: 0;
		background: transparent;
		color: #aaa;
		padding: 4px 10px;
		border-radius: 6px;
		cursor: pointer;
		font-weight: 600;
		font-size: 0.8rem;
		white-space: nowrap;
	}
	.seasons button.active {
		background: #f99e1a;
		color: #16171d;
	}
	h3 {
		margin: 20px 0 8px;
		font-size: 0.8rem;
		color: #aaa;
		font-weight: 600;
	}
	.crowns {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
		gap: 14px;
	}
	.crown {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 10px 12px;
		background: #23242c;
		border-radius: 8px;
		border-left: 3px solid #f99e1a;
	}
	.crown small {
		color: #888;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.crown b {
		font-size: 1.1rem;
	}
	.what {
		color: #ccc;
		font-size: 0.85rem;
	}
	.what strong {
		color: #e6e6ea;
	}
	.runner {
		color: #777;
		font-size: 0.75rem;
	}
	.table-wrap {
		overflow-x: auto;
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
		text-align: left;
		white-space: nowrap;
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
	td.hero,
	td.who {
		font-weight: 600;
	}
	td.rest,
	.metric {
		color: #888;
	}
	.metric {
		font-size: 0.75rem;
	}
	.note {
		color: #888;
		font-size: 0.75rem;
		margin: 12px 0 0;
	}
</style>
