<script lang="ts">
	import { asset } from '$app/paths';
	import List from '@lucide/svelte/icons/list';

	import { PROJECTS, TEAM } from '../model/directory.ts';
	import Avatar from './Avatar.svelte';

	const ITEM = 'flex h-10 items-center gap-2.5 rounded-row px-3 text-subhead/none';
	const COUNT = 'ms-auto text-caption/none font-medium';
	const CAPTION = 'px-3 pt-4.5 pb-1.5 text-caption font-semibold text-label-3';
</script>

<div class="w-62 flex-none border-e border-sep bg-surface-2 px-3 py-5 max-nav:hidden">
	<div class="mb-3 flex h-10 items-center gap-2.5 ps-2 pe-2.5">
		<img src={asset('favicon.svg')} alt="" width="26" height="26" class="size-6.5" />
		<span class="text-[1.0625rem]/none font-bold tracking-[-0.01em] text-label">Boreas</span>
	</div>
	<div class={[ITEM, 'bg-accent-soft font-semibold text-accent-text']}>
		<List size={18} />
		All tasks
		<span class={COUNT}>14</span>
	</div>
	<div class={CAPTION}>Projects</div>
	{#each PROJECTS as { mark, name, count } (name)}
		<div class={[ITEM, 'font-medium text-label-code']}>
			<span
				class="grid size-6 flex-none place-items-center rounded-[0.4375rem] bg-line text-[0.625rem]/none font-semibold text-prose"
			>
				{mark}
			</span>
			{name}
			<span class={[COUNT, 'text-label-3']}>{count}</span>
		</div>
	{/each}
	<div class={CAPTION}>People</div>
	{#each TEAM as { person, count } (person.name)}
		<div class={[ITEM, 'font-medium text-label-code']}>
			<Avatar color={person.color}>{person.initial}</Avatar>
			{person.name}
			<span class={[COUNT, 'text-label-3']}>{count}</span>
		</div>
	{/each}
</div>
