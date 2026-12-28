<script lang="ts">
	import FileText from '@lucide/svelte/icons/file-text';
	import Hash from '@lucide/svelte/icons/hash';
	import Search from '@lucide/svelte/icons/search';
	import type { Attachment } from 'svelte/attachments';

	import { lightDismiss } from '#shared/ui';

	import { find, split, type Found } from '../model/search.ts';

	let { open = $bindable(false) }: { open?: boolean } = $props();

	const SUGGESTED: Found[] = [
		['/docs/getting-started', 'Get started', 'Guides › Start'],
		['/docs/deploy-from-ci', 'Deploy from your pipeline', 'Guides › Automate'],
		[
			'/docs/tasks#lock-a-task-with-a-password',
			'Lock a task with a password',
			'Guides › Use Boreas'
		]
	].map(([href, title, crumb]) => ({ href, title, crumb, section: false }));

	let query = $state('');
	let found = $state<Found[]>();
	let failed = $state(false);
	let active = $state(0);
	let list: HTMLElement;

	const wanted = $derived(query.trim());
	const rows = $derived(wanted ? (found ?? []) : SUGGESTED);
	const message = $derived.by(() => {
		if (!wanted || rows.length) return '';
		if (failed) return 'Search could not load. Check your connection and try again.';
		return found ? `No results for “${wanted}”` : '';
	});

	$effect(() => {
		[active, failed, found] = [0, false, undefined];
		if (!wanted) return;
		let stale = false;
		find(wanted).then(
			(hits) => {
				if (stale) return;
				[found, failed, active] = [hits, false, 0];
			},
			() => {
				if (!stale) failed = true;
			}
		);
		return () => {
			stale = true;
		};
	});

	const sync: Attachment<HTMLDialogElement> = (dialog) => {
		if (open && !dialog.open) dialog.showModal();
		if (!open && dialog.open) dialog.close();
	};

	const close = () => {
		open = false;
		query = '';
		found = undefined;
		active = 0;
	};

	$effect(() => {
		if (open && rows.length)
			list
				.querySelector(`[data-row="${active}"]`)
				?.scrollIntoView({ block: 'nearest', container: 'nearest' });
	});

	const keys = (event: KeyboardEvent) => {
		if (event.key === 'ArrowDown') active = Math.max(0, Math.min(active + 1, rows.length - 1));
		else if (event.key === 'ArrowUp') active = Math.max(active - 1, 0);
		else if (event.key === 'Enter') {
			// An input method confirms a candidate with Enter; Safari reports that press as 229.
			// oxlint-disable-next-line typescript/no-deprecated
			if (event.isComposing || event.keyCode === 229) return;
			list.querySelector<HTMLElement>(`[data-row="${active}"]`)?.click();
		} else return;
		event.preventDefault();
	};
</script>

<dialog
	{@attach sync}
	{@attach lightDismiss}
	closedby="any"
	class="modal fixed inset-x-0 top-[min(6dvh,3.375rem)] bottom-auto mx-auto max-h-[88dvh] w-[min(40rem,calc(100vw-2rem))] flex-col overflow-hidden rounded-[1.25rem] bg-canvas shadow-over open:flex"
	aria-label="Search the docs"
	onclose={close}
>
	<search class="flex min-h-0 flex-col">
		<div class="m-1.5 flex items-center gap-1">
			<label
				class="flex min-h-13 min-w-0 flex-1 items-center gap-3 rounded-card px-3.5 text-label-3 hairline has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-accent-text"
			>
				<Search size={16} />
				<input
					bind:value={query}
					type="search"
					role="combobox"
					aria-expanded="true"
					aria-controls="search-results"
					aria-activedescendant={rows.length ? `search-row-${active}` : undefined}
					aria-label="Search the docs"
					placeholder="Search the docs"
					autocomplete="off"
					spellcheck="false"
					enterkeyhint="search"
					class="h-full min-w-0 flex-1 bg-transparent text-body font-medium text-label outline-none placeholder:font-normal placeholder:text-label-4 [&::-webkit-search-cancel-button]:appearance-none"
					onkeydown={keys}
				/>
			</label>
			<button
				type="button"
				class="min-h-11 cursor-pointer px-2.5 text-subhead font-medium text-accent-text sm:hidden"
				onclick={close}
			>
				Cancel
			</button>
		</div>
		{#if !wanted}
			<p class="px-4 pt-2 pb-1 text-caption font-semibold text-label-3">Suggested</p>
		{/if}
		<div
			bind:this={list}
			id="search-results"
			role="listbox"
			aria-label={wanted ? 'Results' : 'Suggested pages'}
			class="min-h-0 overflow-y-auto overscroll-contain px-1.5 pb-1.5"
		>
			{#each rows as hit, at (hit.href)}
				{const [before, match, after] = $derived(split(hit.title, wanted))}
				<a
					href={hit.href}
					id="search-row-{at}"
					data-row={at}
					role="option"
					aria-selected={active === at}
					class="menu-row py-2.5"
					onclick={close}
					onpointermove={() => (active = at)}
				>
					{#if hit.section}
						<Hash size={16} class="text-icon" />
					{:else}
						<FileText size={16} class="text-icon" />
					{/if}
					<span class="min-w-0">
						<span class="block truncate text-subhead font-medium text-label">
							{before}<mark class="bg-transparent font-semibold text-accent-text">
								{match}
							</mark>{after}
						</span>
						<span class="block truncate text-caption text-label-3">{hit.crumb}</span>
						{#if hit.snippet}
							{const [start, matched, end] = $derived(split(hit.snippet, wanted))}
							<span class="mt-1 line-clamp-2 text-footnote/5 wrap-anywhere text-label-2">
								{start}<mark class="bg-transparent font-semibold text-accent-text">{matched}</mark>{
									end
								}
							</span>
						{/if}
					</span>
				</a>
			{/each}
		</div>
		<p role="status" class="px-4 text-subhead text-label-2 not-empty:pb-4">{message}</p>
	</search>
	<p
		class="flex min-h-9 items-center gap-4 border-t border-sep px-4 text-caption font-medium text-label-3 max-sm:hidden"
	>
		<span><kbd class="kbd">↑↓</kbd> Select</span>
		<span><kbd class="kbd">↵</kbd> Open</span>
		<button type="button" class="ms-auto cursor-pointer" onclick={close}>
			<kbd class="kbd">esc</kbd> Close
		</button>
	</p>
</dialog>
