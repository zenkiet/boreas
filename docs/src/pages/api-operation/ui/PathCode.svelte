<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	import { pathParts } from '#entities/api';

	let {
		path,
		values,
		class: className
	}: { path: string; values?: Record<string, string>; class?: ClassValue } = $props();

	const TONE = {
		slash: 'text-label-4',
		name: '',
		param: 'mx-px rounded-[0.3125rem] bg-accent-soft px-[0.1875rem] py-0.5 text-accent-text'
	};
</script>

<code class={['min-w-0 flex-1 wrap-anywhere font-mono font-medium text-label-code', className]}>
	{#each pathParts(path, values) as part, at (at)}
		{#if at && part.kind === 'slash'}<wbr />{/if}<span class={TONE[part.kind]}>{part.text}</span>
	{/each}
</code>
