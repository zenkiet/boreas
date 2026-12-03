<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	import Inline from './Inline.svelte';

	let {
		items,
		class: className
	}: { items: { title: string; text: string }[]; class?: ClassValue } = $props();
</script>

<div
	class={[
		'grid grid-cols-[repeat(auto-fit,minmax(min(18.75rem,100%),1fr))] gap-x-8 nav:gap-x-0',
		className
	]}
>
	{#each items as { title, text } (title)}
		<div class="border-sep py-4 nav:border-s nav:px-7 nav:py-1 nav:first:border-s-0 nav:first:ps-0">
			<h3 class="text-headline text-label">{title}</h3>
			<p class="mt-1.5"><Inline {text} /></p>
		</div>
	{/each}
</div>
