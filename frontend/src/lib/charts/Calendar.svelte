<script lang="ts">
	// GitHub-style activity grid: one column per week (Mon at top), one cell
	// per day, shaded by games played.
	import { weekdayIdx, fmtDate, addDays, type CalendarCell } from '$lib/history';

	let { cells }: { cells: CalendarCell[] } = $props();

	// One hue, darker = fewer games. Validated against the card surface.
	const RAMP = ['#7a4f12', '#a56a15', '#cf8618', '#f99e1a'];

	const maxGames = $derived(Math.max(1, ...cells.filter((c) => c.kind === 'played').map((c) => c.games)));
	// Bucket edges scale with the player's busiest day so a casual and a
	// grinder both get a readable spread.
	const edges = $derived([1, 0.25, 0.5, 0.75].map((f) => Math.max(1, Math.ceil(maxGames * f))));

	function level(games: number): number {
		let l = 0;
		for (let k = 0; k < edges.length; k++) if (games >= edges[k]) l = k;
		return l;
	}

	// Pad the front so the first column starts on a Monday.
	const lead = $derived(cells.length ? weekdayIdx(cells[0].date) : 0);
	const slots = $derived([...Array(lead).fill(null), ...cells] as (CalendarCell | null)[]);
	const weeks = $derived(Math.ceil(slots.length / 7));

	const size = 13;
	const gap = 3;
	const labelW = 28;
	const top = 16;

	const months = $derived(
		Array.from({ length: weeks }, (_, w) => slots[w * 7] ?? slots[w * 7 + lead])
			.map((c, w) => ({ w, c }))
			.filter(({ c, w }) => c && (w === 0 || Number(c.date.slice(8)) <= 7))
			.map(({ c, w }) => ({
				w,
				label: new Date(c!.date + 'T00:00:00Z').toLocaleDateString('en-US', { month: 'short', timeZone: 'UTC' })
			}))
			.filter((m, k, all) => k === 0 || m.w - all[k - 1].w >= 3)
	);

	let hover = $state<{ c: CalendarCell; x: number; y: number } | null>(null);

	function describe(c: CalendarCell): string {
		const day = new Date(c.date + 'T00:00:00Z').toLocaleDateString('en-US', {
			weekday: 'short',
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
		if (c.kind === 'nodata') return `${day} · no snapshot`;
		if (c.kind === 'multi') {
			if (c.span > 1)
				return `${fmtDate(c.date)} to ${fmtDate(addDays(c.date, c.span - 1))} · ${c.games} games, ${c.won}W ${c.games - c.won}L (fetch missed, can't split by day)`;
			return `${day} · part of a missed-fetch window`;
		}
		if (c.kind === 'idle') return `${day} · didn't play`;
		return `${day} · ${c.games} ${c.games === 1 ? 'game' : 'games'}, ${c.won}W ${c.games - c.won}L`;
	}
</script>

<div class="cal">
	<div class="scroll">
		<svg width={labelW + weeks * (size + gap)} height={top + 7 * (size + gap)} role="img" aria-label="Daily activity calendar">
			<defs>
				<pattern id="missed" width="5" height="5" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
					<rect width="5" height="5" fill="#2a2b33" />
					<line x1="0" y1="0" x2="0" y2="5" stroke="#7a4f12" stroke-width="2" />
				</pattern>
			</defs>

			{#each months as m (m.w)}
				<text class="axis" x={labelW + m.w * (size + gap)} y="10">{m.label}</text>
			{/each}
			{#each ['Mon', 'Wed', 'Fri'] as d, k (d)}
				<text class="axis" x="0" y={top + (k * 2) * (size + gap) + size - 2}>{d}</text>
			{/each}

			{#each slots as c, i (i)}
				{#if c}
					{@const cx = labelW + Math.floor(i / 7) * (size + gap)}
					{@const cy = top + (i % 7) * (size + gap)}
					<rect
						x={cx}
						y={cy}
						width={size}
						height={size}
						rx="3"
						class={c.kind}
						fill={c.kind === 'played'
							? RAMP[level(c.games)]
							: c.kind === 'multi'
								? 'url(#missed)'
								: c.kind === 'idle'
									? '#2a2b33'
									: 'transparent'}
						role="presentation"
						onpointerenter={() => (hover = { c, x: cx, y: cy })}
						onpointerdown={() => (hover = { c, x: cx, y: cy })}
						onpointerleave={() => (hover = null)}
					/>
				{/if}
			{/each}
		</svg>
		{#if hover}
			<div
				class="tip"
				class:flip={hover.x > 200}
				style="left: {hover.x + size / 2}px; top: {hover.y - 6}px"
			>
				{describe(hover.c)}
			</div>
		{/if}
	</div>

	<div class="legend">
		<span>Fewer</span>
		{#each RAMP as color, k (color)}
			<i style="background: {color}" title="{edges[k]}{k < 3 ? `-${edges[k + 1] - 1}` : '+'} games"></i>
		{/each}
		<span>More</span>
		<span class="sep"></span>
		<i style="background: #2a2b33"></i><span>Off</span>
		<i class="hatch"></i><span>Fetch missed</span>
	</div>
</div>

<style>
	.cal {
		position: relative;
	}
	.scroll {
		position: relative;
		overflow-x: auto;
		padding-bottom: 4px;
	}
	svg {
		display: block;
	}
	.axis {
		fill: #888;
		font-size: 10px;
	}
	rect.nodata {
		stroke: #3a3b44;
		stroke-dasharray: 2 2;
	}
	.tip {
		position: absolute;
		transform: translate(-10px, -100%);
		background: #2a2b33;
		border: 1px solid #3a3b44;
		border-radius: 6px;
		padding: 5px 8px;
		font-size: 0.75rem;
		color: #e6e6ea;
		white-space: nowrap;
		pointer-events: none;
		z-index: 2;
	}
	.tip.flip {
		transform: translate(calc(-100% + 10px), -100%);
	}
	.legend {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 4px;
		font-size: 0.7rem;
		color: #888;
		margin-top: 8px;
	}
	.legend i {
		display: inline-block;
		width: 11px;
		height: 11px;
		border-radius: 2px;
	}
	.legend .hatch {
		background: repeating-linear-gradient(45deg, #2a2b33 0 2px, #7a4f12 2px 4px);
	}
	.legend .sep {
		width: 10px;
	}
	.legend span {
		margin-right: 2px;
	}
</style>
