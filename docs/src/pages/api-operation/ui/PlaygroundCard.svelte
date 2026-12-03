<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import type { Snippet } from 'svelte';

	let { title, side, children }: { title: string; side?: Snippet; children: Snippet } = $props();
</script>

<section class="card relative mt-3 first-of-type:mt-0">
	<details open class="group">
		<summary
			class="flex min-h-11.5 cursor-pointer list-none items-center gap-2 rounded-card ps-4 pe-3 text-subhead font-medium text-label [&::-webkit-details-marker]:hidden"
		>
			<ChevronDown
				size={14}
				class="text-label-3 group-not-open:-rotate-90 motion-safe:transition-transform"
			/>
			{title}
		</summary>
		<div class="border-t border-sep px-4 py-1">{@render children()}</div>
	</details>
	{#if side}
		<div class="absolute end-3 top-0 flex min-h-11.5 items-center gap-2.5">{@render side()}</div>
	{/if}
</section>
