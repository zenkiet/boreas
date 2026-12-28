<script lang="ts">
	import Link from '@lucide/svelte/icons/link';
	import type { Snippet } from 'svelte';

	let {
		id,
		title,
		note,
		children
	}: { id: string; title: string; note?: string; children: Snippet } = $props();
</script>

<section aria-labelledby={id}>
	<div class="mt-7 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 pb-2">
		<h2 {id} tabindex="-1" class="group relative text-headline tracking-[-0.01em] text-label">
			{title}
			<!-- Narrow screens have no margin for the anchor, so it follows the title there. -->
			<a
				href="#{id}"
				aria-label="Link to {title}"
				class="absolute -start-9 top-1/2 grid size-6 -translate-y-1/2 place-items-center rounded-chip bg-canvas text-label-3 opacity-0 hairline group-hover:opacity-100 focus-visible:opacity-100 motion-safe:transition-opacity max-nav:static max-nav:ms-1.5 max-nav:inline-grid max-nav:translate-y-0 max-nav:align-middle"
			>
				<Link size={12} />
			</a>
		</h2>
		{#if note}<span class="font-mono text-caption text-label-2">{note}</span>{/if}
	</div>
	{@render children()}
</section>
