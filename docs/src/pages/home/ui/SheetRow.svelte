<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';

	let { class: className, children }: { class?: ClassValue; children: Snippet } = $props();
</script>

<div
	class={[
		'flex min-h-11 items-center gap-2.5 border-t border-fill-3 px-4.5 py-2 whitespace-nowrap',
		className
	]}
>
	{@render children()}
</div>
