<script lang="ts">
	let {
		soft = false,
		hills = true,
		time
	}: {
		soft?: boolean;
		hills?: boolean;
		time?: 'morning' | 'noon' | 'afternoon' | 'evening';
	} = $props();

	const STAR = (r: number) => `M0 ${-r}Q0 0 ${r} 0Q0 0 0 ${r}Q0 0 ${-r} 0Q0 0 0 ${-r}Z`;

	const STARS = [
		[96, 54, 5],
		[340, 30, 3.6],
		[790, 64, 4.4],
		[1090, 38, 3.4],
		[1150, 210, 5.6],
		[60, 300, 3.8]
	];

	const WINDS = [
		['M-40 150C180 120 330 190 560 150S960 96 1260 140', 2],
		['M-40 250C220 220 420 290 660 244S1010 200 1260 236', 1.5],
		['M-40 96C160 80 380 120 600 92S980 60 1260 84', 1.5]
	] as const;
</script>

<div class={['sky', soft && 'sky-soft']}></div>
{#if time}
	<div class="sky-tint {time}"></div>
{/if}
<svg
	class="absolute inset-0 size-full"
	viewBox="0 0 1216 520"
	preserveAspectRatio="xMidYMid slice"
	aria-hidden="true"
>
	<g>
		{#each STARS as [x, y, r] (x)}
			<path class="star" transform="translate({x} {y})" d={STAR(r)} />
		{/each}
	</g>
	<g opacity="0.7">
		{#each WINDS as [d, width] (d)}
			<path class="wind" pathLength="1000" stroke-width={width} {d} />
		{/each}
	</g>
</svg>
{#if hills}
	<svg
		class="absolute inset-x-0 bottom-0 h-[22%] min-h-28 w-full"
		viewBox="0 0 1216 140"
		preserveAspectRatio="none"
		aria-hidden="true"
	>
		<path
			class="fill-hill-1"
			d="M0 24C100 12 210-6 330-2S560 40 700 38S910 0 1030 4S1170 24 1216 28V140H0Z"
		/>
		<path
			fill="none"
			stroke="#fff"
			stroke-opacity="0.9"
			stroke-width="1.5"
			d="M0 24C100 12 210-6 330-2S560 40 700 38S910 0 1030 4S1170 24 1216 28"
		/>
		<path class="fill-hill-2" d="M0 68C120 56 250 40 390 44S640 82 790 80S1050 48 1216 58V140H0Z" />
	</svg>
{/if}
