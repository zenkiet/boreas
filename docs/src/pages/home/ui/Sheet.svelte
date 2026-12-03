<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';

	let {
		head,
		bleed = false,
		class: className,
		children
	}: { head?: Snippet; bleed?: boolean; class?: ClassValue; children: Snippet } = $props();
</script>

<div
	class={[
		'absolute top-8.5 -bottom-10 left-9 rounded-row bg-white text-subhead text-prose shadow-[0_0_0_1px_var(--app-cast-10),0_12px_28px_-12px_var(--app-cast-20)]',
		bleed ? '-right-22.5' : 'right-9',
		className
	]}
>
	{#if head}
		<div
			class="flex items-center justify-between gap-3 px-4.5 pt-3.5 pb-2.5 font-semibold text-label"
		>
			{@render head()}
		</div>
	{/if}
	{@render children()}
</div>
