<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		compact = false,
		children
	}: { title: string; compact?: boolean; children: Snippet } = $props();
</script>

<div class="grid items-start gap-x-12 gap-y-5 nav:grid-cols-12">
	<h2
		class={[
			'reveal display relative nav:col-span-6',
			compact ? 'text-3xl nav:text-title2' : 'text-title2 nav:text-title1'
		]}
	>
		{title}
	</h2>
	<div class="nav:col-span-5 nav:col-start-8">{@render children()}</div>
</div>
