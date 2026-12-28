<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import ListTree from '@lucide/svelte/icons/list-tree';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import type { Heading } from '#shared/content';
	import { dismissMenu } from '#shared/ui';

	let { headings, compact = false }: { headings: Heading[]; compact?: boolean } = $props();
	let menu = $state<HTMLDetailsElement>();

	let current = $state('');

	// Use the same offset as fragment navigation, including the sticky header.
	const spy: Attachment<HTMLElement> = (nav) => {
		const targets = headings.flatMap(({ id }) => document.getElementById(id) ?? []);
		const root = document.documentElement;
		const pick = () => {
			if (!nav.getClientRects().length) return;
			const offset = parseFloat(getComputedStyle(root).scrollPaddingBlockStart) + 1;
			const end = innerHeight + scrollY >= root.scrollHeight - 1;
			const above = targets.findLast((target) => target.getBoundingClientRect().top <= offset);
			current = (end ? targets.at(-1) : above)?.id ?? headings[0]?.id ?? '';
		};
		const details = nav.closest('details');
		if (details)
			return on(details, 'toggle', () => {
				if (details.open) pick();
			});
		pick();
		const offScroll = on(window, 'scroll', pick, { passive: true });
		const resize = new ResizeObserver(pick);
		resize.observe(nav);
		return () => {
			offScroll();
			resize.disconnect();
		};
	};
</script>

{#snippet links()}
	<nav aria-label="On this page" {@attach spy}>
		{#if !compact}
			<h2 class="mb-1 flex items-center gap-2 text-subhead/6 font-medium text-prose">
				<ListTree size={14} />
				On this page
			</h2>
		{/if}
		<ul>
			{#each headings as { id, text, depth } (id)}
				<li>
					<a
						href="#{id}"
						onclick={() => {
							if (menu) menu.open = false;
						}}
						aria-current={current === id ? 'location' : undefined}
						class={[
							'block py-1.25 text-subhead/5 text-label-2 transition-colors duration-150 hover:text-label aria-[current]:font-medium aria-[current]:text-accent-text',
							compact && 'py-2.5',
							depth === 3 && 'ps-4'
						]}
					>
						{text}
					</a>
				</li>
			{/each}
		</ul>
	</nav>
{/snippet}

{#if headings.length}
	{#if compact}
		<details class="group" bind:this={menu} {@attach dismissMenu}>
			<summary
				class="flex min-h-11 cursor-pointer list-none items-center gap-1 text-subhead font-medium text-label [&::-webkit-details-marker]:hidden"
			>
				<ListTree size={17} class="@[23rem]/shell:hidden" />
				<span class="whitespace-nowrap @max-[23rem]/shell:sr-only">On this page</span>
				<ChevronDown size={15} class="group-open:rotate-180 motion-safe:transition-transform" />
			</summary>
			<div
				class="menu-panel absolute start-3 top-full mt-1 max-h-[calc(100dvh-var(--bar)-1rem)] w-[min(22rem,100%-1.5rem)] overflow-y-auto overscroll-contain rounded-row bg-canvas px-4 py-2 shadow-over @[52rem]/shell:start-90"
			>
				{@render links()}
			</div>
		</details>
	{:else}
		{@render links()}
	{/if}
{/if}
