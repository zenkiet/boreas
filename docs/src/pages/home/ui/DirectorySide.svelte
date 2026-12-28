<script lang="ts">
	import { asset } from '$app/paths';
	import List from '@lucide/svelte/icons/list';

	import { ALL, PROJECTS, TEAM } from '../model/directory.ts';
	import DirectoryAvatar from './DirectoryAvatar.svelte';

	let { scope, select }: { scope: typeof ALL; select: (next: typeof ALL) => void } = $props();
</script>

<div
	class="hidden w-56 flex-none border-e border-sep bg-surface-2 px-3.5 py-5 @min-[62rem]/directory:block"
>
	<div class="mb-5 flex items-center gap-2.5 px-2.5 text-xl font-bold tracking-tight text-label">
		<img src={asset('favicon.svg')} alt="" width="26" height="26" />
		Boreas
	</div>
	<button type="button" aria-pressed={scope === ALL} onclick={() => select(ALL)}>
		<List size={17} />
		{ALL.name}
		<span>{ALL.tasks.length}</span>
	</button>
	<p>Projects</p>
	{#each PROJECTS as project (project.slug)}
		<button type="button" aria-pressed={scope === project} onclick={() => select(project)}>
			<span
				aria-hidden="true"
				class="grid size-6 place-items-center rounded-chip bg-fill-2 text-[0.625rem]/none font-semibold"
			>
				{project.mark}
			</span>
			{project.name}
			<span>{project.tasks.length}</span>
		</button>
	{/each}
	<p>People</p>
	{#each TEAM as person (person.name)}
		<button type="button" aria-pressed={scope === person} onclick={() => select(person)}>
			<DirectoryAvatar name={person.name} color={person.color} />
			{person.name}
			<span>{person.tasks.length}</span>
		</button>
	{/each}
</div>

<style>
	p {
		margin: 1.25rem 0.625rem 0.375rem;
		color: var(--app-label-3);
		font-size: var(--text-caption);
		line-height: 1.25rem;
		font-weight: 600;
	}

	button {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		width: 100%;
		min-height: 2.375rem;
		padding: 0.375rem 0.625rem;
		border-radius: var(--radius-ctl);
		font-size: var(--text-subhead);
		font-weight: 500;
		color: var(--app-label-code);
		cursor: pointer;
	}

	button > span:last-child {
		margin-inline-start: auto;
		color: var(--app-label-3);
		font-size: var(--text-caption);
		font-variant-numeric: tabular-nums;
	}

	button:hover {
		background: var(--app-fill-2);
	}

	button[aria-pressed='true'] {
		background: var(--app-accent-soft);
		font-weight: 600;
		color: var(--app-accent-text);
	}

	button[aria-pressed='true'] > span:last-child {
		color: inherit;
	}
</style>
