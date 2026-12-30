<script lang="ts">
	// Small dependency-free line chart: evenly spaced dates on x, gaps where a
	// value is null, optional reference line and vertical markers, and a
	// crosshair tooltip on hover/touch.
	import { fmtDate } from '$lib/history';

	type Series = { name: string; color: string; values: (number | null)[] };
	type Tick = { value: number; label: string };

	let {
		dates,
		series,
		yMin,
		yMax,
		yTicks,
		reference = null,
		markers = [],
		height = 220,
		fmt = (v: number) => v.toFixed(0),
		extra = null,
		label
	}: {
		dates: string[];
		series: Series[];
		yMin: number;
		yMax: number;
		yTicks: Tick[];
		reference?: { value: number; label: string } | null;
		markers?: { date: string; label: string }[];
		height?: number;
		fmt?: (v: number) => string;
		extra?: ((i: number) => string) | null;
		label: string;
	} = $props();

	let width = $state(600);
	let hover = $state<number | null>(null);

	// Narrower margins on phones; the labels still fit.
	const pad = $derived(
		width < 500
			? { top: 12, right: 56, bottom: 24, left: 70 }
			: { top: 12, right: 72, bottom: 24, left: 84 }
	);
	const innerW = $derived(Math.max(10, width - pad.left - pad.right));
	const innerH = $derived(height - pad.top - pad.bottom);

	const x = (i: number) => pad.left + (dates.length > 1 ? (i / (dates.length - 1)) * innerW : innerW / 2);
	const y = (v: number) => pad.top + innerH - ((v - yMin) / (yMax - yMin || 1)) * innerH;

	function path(values: (number | null)[]): string {
		let d = '';
		let pen = false;
		values.forEach((v, i) => {
			if (v === null) {
				pen = false;
				return;
			}
			d += `${pen ? 'L' : 'M'}${x(i).toFixed(1)},${y(v).toFixed(1)}`;
			pen = true;
		});
		return d;
	}

	// Lone points (null on both sides) don't draw as a line, so dot them.
	function lonePoints(values: (number | null)[]): number[] {
		return values
			.map((v, i) => (v !== null && values[i - 1] == null && values[i + 1] == null ? i : -1))
			.filter((i) => i >= 0);
	}

	// Month ticks on the first of each month.
	const monthTicks = $derived(
		dates
			.map((d, i) => ({ d, i }))
			.filter(({ d, i }) => d.endsWith('-01') || i === 0)
			.map(({ d, i }) => ({
				i,
				label: new Date(d + 'T00:00:00Z').toLocaleDateString('en-US', { month: 'short', timeZone: 'UTC' })
			}))
			.filter((t, k, all) => k === 0 || x(t.i) - x(all[k - 1].i) > 36)
	);

	// Direct labels at each line's last value, nudged apart so they don't overlap.
	const endLabels = $derived.by(() => {
		if (series.length < 2) return [];
		const raw = series
			.map((s) => {
				let i = s.values.length - 1;
				while (i >= 0 && s.values[i] === null) i--;
				return i < 0 ? null : { name: s.name, color: s.color, i, y: y(s.values[i]!) };
			})
			.filter((l) => l !== null)
			.sort((a, b) => a.y - b.y);
		for (let k = 1; k < raw.length; k++) {
			if (raw[k].y - raw[k - 1].y < 14) raw[k].y = raw[k - 1].y + 14;
		}
		return raw;
	});

	function onMove(e: PointerEvent) {
		const rect = (e.currentTarget as SVGElement).getBoundingClientRect();
		const px = e.clientX - rect.left;
		const i = Math.round(((px - pad.left) / innerW) * (dates.length - 1));
		hover = Math.min(dates.length - 1, Math.max(0, i));
	}

	const tipLeft = $derived(hover === null ? 0 : x(hover));
	const tipFlip = $derived(hover !== null && x(hover) > width * 0.6);
</script>

<div class="chart" bind:clientWidth={width}>
	{#if series.length > 1}
		<div class="legend">
			{#each series as s (s.name)}
				<span><i style="background: {s.color}"></i>{s.name}</span>
			{/each}
		</div>
	{/if}

	<svg
		{width}
		{height}
		role="img"
		aria-label={label}
		onpointermove={onMove}
		onpointerdown={onMove}
		onpointerleave={() => (hover = null)}
	>
		{#each yTicks as t (t.value)}
			<line class="grid" x1={pad.left} x2={pad.left + innerW} y1={y(t.value)} y2={y(t.value)} />
			<text class="axis" x={pad.left - 8} y={y(t.value)} text-anchor="end" dominant-baseline="middle">
				{t.label}
			</text>
		{/each}

		{#each monthTicks as t (t.i)}
			<text class="axis" x={x(t.i)} y={height - 6} text-anchor="middle">{t.label}</text>
		{/each}

		{#each markers as m (m.date)}
			{@const i = dates.indexOf(m.date)}
			{#if i >= 0}
				<line class="marker" x1={x(i)} x2={x(i)} y1={pad.top} y2={pad.top + innerH} />
				<text class="axis" x={x(i) + 4} y={pad.top + 10}>{m.label}</text>
			{/if}
		{/each}

		{#if reference}
			<line
				class="ref"
				x1={pad.left}
				x2={pad.left + innerW}
				y1={y(reference.value)}
				y2={y(reference.value)}
			/>
			<text class="axis" x={pad.left + innerW + 6} y={y(reference.value)} dominant-baseline="middle">
				{reference.label}
			</text>
		{/if}

		{#each series as s (s.name)}
			<path d={path(s.values)} fill="none" stroke={s.color} stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
			{#each lonePoints(s.values) as i (i)}
				<circle cx={x(i)} cy={y(s.values[i]!)} r="3" fill={s.color} />
			{/each}
		{/each}

		{#each endLabels as l (l.name)}
			<text class="end" x={x(l.i) + 8} y={l.y} dominant-baseline="middle">{l.name}</text>
		{/each}

		{#if hover !== null}
			<line class="cross" x1={x(hover)} x2={x(hover)} y1={pad.top} y2={pad.top + innerH} />
			{#each series as s (s.name)}
				{#if s.values[hover] !== null}
					<circle class="dot" cx={x(hover)} cy={y(s.values[hover]!)} r="4.5" fill={s.color} />
				{/if}
			{/each}
		{/if}

		<!-- transparent hit area so the whole plot answers the pointer -->
		<rect x={pad.left} y={pad.top} width={innerW} height={innerH} fill="transparent" />
	</svg>

	{#if hover !== null}
		<div class="tip" class:flip={tipFlip} style="left: {tipLeft}px">
			<b>{fmtDate(dates[hover])}</b>
			{#each series as s (s.name)}
				<div>
					<i style="background: {s.color}"></i>
					{#if series.length > 1}{s.name}:{/if}
					{s.values[hover] === null ? 'n/a' : fmt(s.values[hover]!)}
				</div>
			{/each}
			{#if extra}<div class="extra">{extra(hover)}</div>{/if}
		</div>
	{/if}
</div>

<style>
	.chart {
		position: relative;
		width: 100%;
		touch-action: pan-y;
	}
	svg {
		display: block;
		overflow: visible;
	}
	.legend {
		display: flex;
		gap: 14px;
		flex-wrap: wrap;
		font-size: 0.75rem;
		color: #aaa;
		margin-bottom: 6px;
	}
	.legend i,
	.tip i {
		display: inline-block;
		width: 10px;
		height: 3px;
		border-radius: 2px;
		margin-right: 5px;
		vertical-align: middle;
	}
	.grid {
		stroke: #2c2d36;
		stroke-width: 1;
	}
	.axis {
		fill: #888;
		font-size: 11px;
	}
	.end {
		fill: #e6e6ea;
		font-size: 11px;
	}
	.ref {
		stroke: #888;
		stroke-dasharray: 4 4;
		stroke-width: 1;
	}
	.marker {
		stroke: #555;
		stroke-dasharray: 2 3;
	}
	.cross {
		stroke: #666;
		stroke-width: 1;
	}
	.dot {
		stroke: #1f2027;
		stroke-width: 2;
	}
	.tip {
		position: absolute;
		top: 0;
		transform: translateX(12px);
		background: #2a2b33;
		border: 1px solid #3a3b44;
		border-radius: 6px;
		padding: 6px 8px;
		font-size: 0.75rem;
		color: #e6e6ea;
		pointer-events: none;
		white-space: nowrap;
		z-index: 2;
	}
	.tip.flip {
		transform: translateX(calc(-100% - 12px));
	}
	.tip .extra {
		color: #999;
		margin-top: 2px;
	}
</style>
