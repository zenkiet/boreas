<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	let {
		id,
		label,
		items,
		value = $bindable(),
		segmented = false,
		lead
	}: {
		id: string;
		label: string;
		items: { id: string; label: string }[];
		value: string;
		segmented?: boolean;
		lead?: Snippet<[string]>;
	} = $props();

	const LINE =
		'relative h-11 gap-1 px-1.5 text-footnote/none text-label-3 -outline-offset-2 hover:text-label aria-selected:text-accent-text aria-selected:after:absolute aria-selected:after:inset-x-1.5 aria-selected:after:bottom-0 aria-selected:after:rounded-full aria-selected:after:border-b-2 aria-selected:after:border-accent-text';
	const PILL =
		'h-6 rounded-full px-2.5 text-caption/none text-label-2 aria-selected:bg-canvas aria-selected:text-label aria-selected:shadow-[0_0_0_1px_var(--app-cast-10),0_1px_2px_var(--app-cast-08)] forced-colors:aria-selected:outline';

	const roving: Attachment<HTMLElement> = (list) =>
		on(list, 'keydown', (event) => {
			const tabs = [...list.querySelectorAll<HTMLElement>('[role="tab"]')];
			const at = tabs.findIndex((tab) => tab === event.target);
			const to = { ArrowRight: at + 1, ArrowLeft: at - 1, Home: 0, End: tabs.length - 1 }[
				event.key
			];
			if (at < 0 || to === undefined) return;
			event.preventDefault();
			const tab = tabs[(to + tabs.length) % tabs.length];
			tab.focus();
			tab.click();
		});
</script>

<div
	role="tablist"
	aria-label={label}
	class={
		segmented
			? 'inline-flex flex-none rounded-full bg-fill-3 p-0.5'
			: 'flex min-w-0 flex-wrap self-stretch'
	}
	{@attach roving}
>
	{#each items as item (item.id)}
		<button
			type="button"
			role="tab"
			id="{id}-{item.id}"
			aria-selected={item.id === value}
			tabindex={item.id === value ? 0 : -1}
			class={[
				'inline-flex flex-none cursor-pointer items-center font-medium',
				segmented ? PILL : LINE
			]}
			onclick={() => (value = item.id)}
		>
			{@render lead?.(item.id)}{item.label}
		</button>
	{/each}
</div>
