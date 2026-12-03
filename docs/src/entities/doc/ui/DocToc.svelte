<script lang="ts">
	import ListTree from '@lucide/svelte/icons/list-tree';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import type { Heading } from '#shared/content';

	let { headings }: { headings: Heading[] } = $props();

	let current = $state('');

	// With scroll-target-group the browser highlights the link and aria-current follows when scrolling
	// stops; elsewhere the current section is the last heading above the scroll padding, or the last
	// one once the page can scroll no further.
	const spy: Attachment<HTMLElement> = (nav) => {
		const targets = headings.flatMap(({ id }) => document.getElementById(id) ?? []);
		if (CSS.supports('scroll-target-group: auto')) {
			// :target-current settles two frames after scrolling ends.
			const sync = () =>
				requestAnimationFrame(() =>
					requestAnimationFrame(() => {
						current = nav.querySelector('a:target-current')?.getAttribute('href')?.slice(1) ?? '';
					})
				);
			sync();
			return on(document, 'scrollend', sync);
		}
		const root = document.documentElement;
		const offset = parseFloat(getComputedStyle(root).scrollPaddingBlockStart) + 1;
		const pick = () => {
			const end = innerHeight + scrollY >= root.scrollHeight - 1;
			const above = targets.findLast((target) => target.getBoundingClientRect().top <= offset);
			current = (end ? targets.at(-1) : above)?.id ?? headings[0]?.id ?? '';
		};
		pick();
		return on(window, 'scroll', pick, { passive: true });
	};
</script>

{#if headings.length}
	<nav aria-label="On this page" {@attach spy}>
		<h2 class="mb-1 flex items-center gap-2 text-subhead/6 font-medium text-prose">
			<ListTree size={14} />
			On this page
		</h2>
		<ul>
			{#each headings as { id, text, depth } (id)}
				<li>
					<a
						href="#{id}"
						aria-current={current === id ? 'location' : undefined}
						class={[
							'block py-1 text-subhead/6 text-label-2 transition-colors duration-150 hover:text-label',
							depth === 3 && 'ps-4'
						]}
					>
						{text}
					</a>
				</li>
			{/each}
		</ul>
	</nav>
{/if}

<style>
	nav {
		scroll-target-group: auto;
	}

	a:target-current {
		font-weight: 500;
		color: var(--app-accent-text);
	}

	@supports not (scroll-target-group: auto) {
		a[aria-current] {
			font-weight: 500;
			color: var(--app-accent-text);
		}
	}
</style>
