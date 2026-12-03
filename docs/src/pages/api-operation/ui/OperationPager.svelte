<script lang="ts">
	import { MethodPill, apiHref, shortPath } from '#entities/api';
	import type { ApiNavItem } from '#shared/content';

	let { previous, next }: { previous?: ApiNavItem; next?: ApiNavItem } = $props();
</script>

{#snippet card(item: ApiNavItem, label: string, end: boolean)}
	<a
		href={apiHref(item.slug)}
		class={[
			'card flex min-w-0 flex-col gap-1 px-6 py-5 hover:shadow-[0_0_0_1px_var(--app-accent),0_4px_8px_-2px_var(--app-cast-06)]',
			end && 'col-start-2 items-end text-end'
		]}
	>
		<span class="text-caption text-label-3">{label}</span>
		<span class="text-body font-semibold text-label">{item.summary}</span>
		<span
			class="mt-1.5 flex max-w-full items-center gap-2 font-mono text-caption/5.5 font-medium text-label-2"
		>
			<MethodPill method={item.method} />
			<span class="truncate">{shortPath(item.path)}</span>
		</span>
	</a>
{/snippet}

<nav aria-label="Previous and next" class="grid grid-cols-2 gap-3">
	{#if previous}{@render card(previous, 'Previous', false)}{/if}
	{#if next}{@render card(next, 'Next', true)}{/if}
</nav>
