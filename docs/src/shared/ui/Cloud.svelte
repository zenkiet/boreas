<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	let { far = false, class: className }: { far?: boolean; class?: ClassValue } = $props();

	const PUFFS = [
		[150, 120, 62],
		[250, 95, 78],
		[345, 118, 64],
		[95, 150, 46],
		[200, 150, 58],
		[300, 152, 60],
		[400, 150, 48],
		[448, 165, 36]
	];
</script>

<svg class={['cloud', far && 'cloud-far', className]} viewBox="0 0 520 230" aria-hidden="true">
	{#each PUFFS as [x, y, r] (x)}
		<circle cx={x} cy={y + r * 0.16} {r} class="fill-cloud-shade" />
		<circle cx={x} cy={y} {r} fill="#fff" />
	{/each}
	<rect x="50" y="150" width="410" height="56" rx="28" fill="#fff" />
</svg>
