<script lang="ts">
	import type { NavItem } from '#shared/content';
	import { docHref } from '#shared/ui';

	let { previous, next }: { previous?: NavItem; next?: NavItem } = $props();
</script>

{#snippet card(item: NavItem, label: string, end: boolean)}
	<a
		href={docHref(item.slug)}
		class={['card flex flex-col gap-1 px-6 py-5', end && 'col-start-2 text-end']}
	>
		<span class="text-caption text-label-3">{label}</span>
		<span class="text-body font-semibold text-label">{item.title}</span>
	</a>
{/snippet}

<nav aria-label="Pagination" class="grid grid-cols-2 gap-4">
	{#if previous}{@render card(previous, 'Previous', false)}{/if}
	{#if next}{@render card(next, 'Next', true)}{/if}
</nav>
