<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';

	let {
		color,
		class: className,
		children
	}: { color: string; class?: ClassValue; children: Snippet } = $props();
</script>

<span
	class={[
		'grid size-6.5 flex-none place-items-center rounded-full text-[0.6875rem]/none font-semibold text-white',
		className
	]}
	style:background-color={color}
>
	{@render children()}
</span>
