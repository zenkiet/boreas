<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		height,
		stars,
		winds,
		hills,
		ridge = 0,
		sunrise = false,
		dusk = false,
		children
	}: {
		height: number;
		stars: [x: number, y: number, r: number][];
		winds: [d: string, width: number][];
		hills: number;
		ridge?: number;
		sunrise?: boolean;
		dusk?: boolean;
		children: Snippet;
	} = $props();

	const CREST = 'M0 84C120 68 250 46 400 52S660 100 820 98S1070 56 1210 60S1340 82 1384 88';
	const FRONT = 'M0 138C140 124 300 104 470 110S760 154 940 152S1230 116 1384 126';

	const star = (r: number) => `M0 ${-r}Q0 0 ${r} 0Q0 0 0 ${r}Q0 0 ${-r} 0Q0 0 0 ${-r}Z`;
</script>

{#if sunrise}
	<div class="night"></div>
{/if}
<div class={['sky', sunrise && 'dawn', dusk && 'dusk']}></div>
{#if sunrise}
	<div class="sun-glow"></div>
{/if}
<svg
	class="absolute inset-0 size-full"
	viewBox="0 0 1384 {height}"
	preserveAspectRatio="xMidYMid slice"
	aria-hidden="true"
>
	<g class={[dusk && 'dusk-stars']}>
		{#each stars as [x, y, r], at (x)}
			<path class="star" style:--k={at} transform="translate({x} {y})" d={star(r)} />
		{/each}
	</g>
	<g opacity="0.8">
		{#each winds as [d, width] (d)}
			<path class="wind" pathLength="1000" stroke-width={width} {d} />
		{/each}
	</g>
</svg>
{#if dusk}
	<span class="shooting-star"></span>
{/if}
{@render children()}
<svg
	class={['absolute inset-x-0 bottom-0 w-full', dusk && 'dusk-hills']}
	style:height="{hills / 16}rem"
	viewBox="0 0 1384 {hills}"
	preserveAspectRatio="none"
	aria-hidden="true"
>
	<path class="fill-hill-1" d="{CREST}V{hills}H0Z" />
	<path fill="none" stroke="#fff" stroke-opacity="0.9" stroke-width="1.5" d={CREST} />
	<path class="fill-hill-2" transform="translate(0 {ridge})" d="{FRONT}V{hills}H0Z" />
	{#if sunrise}
		<path class="night-veil" d="{CREST}V{hills}H0Z" />
	{/if}
</svg>
