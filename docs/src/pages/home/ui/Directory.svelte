<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import { fly } from 'svelte/transition';

	import { playOnView, StatusGlyph, timeline } from '#shared/ui';

	import { FILTERS, GROUPS, type Pipe } from '../model/directory.ts';
	import DirectoryRow from './DirectoryRow.svelte';
	import DirectorySide from './DirectorySide.svelte';

	const HEADS = ['', 'Task', 'Description', 'Project', '', 'Pipeline', 'Updated', ''];
	const FILTER = 'inline-flex h-9 items-center gap-2 rounded-full px-3.5 text-subhead/none';
	const RUNS = [
		{ id: 'rider-207', steps: ['Image · 92%', 'Deploying'] },
		{ id: 'web-519', steps: ['Image · 30%', 'Image · 70%', 'Deploying'] }
	];

	let playing = $state(false);
	let live = $state<Record<string, { pipe: Pipe; ready?: boolean }>>({});
	let counts = $state<Record<string, number>>({});

	$effect(() => {
		if (!playing) return;
		[live, counts] = [{}, {}];
		return timeline(async (wait) => {
			for (;;) {
				for (const { id, steps } of RUNS) {
					await wait(1600);
					for (const label of steps) {
						live[id] = { pipe: { kind: 'running', label } };
						await wait(750);
					}
					live[id] = { pipe: { kind: 'deployed', label: 'Deployed · just now' }, ready: true };
					counts = { progress: 4, ready: 8 };
					await wait(3200);
					delete live[id];
					counts = {};
				}
			}
		});
	});
</script>

{#snippet tally(kind: string, value: number)}
	<span class="inline-grid overflow-hidden">
		{#key counts[kind] ?? value}
			<span
				class="[grid-area:1/1]"
				in:fly={{ y: 12, duration: 380 }}
				out:fly={{ y: -12, duration: 380 }}
			>
				{counts[kind] ?? value}
			</span>
		{/key}
	</span>
{/snippet}

<div
	class="pointer-events-none relative flex h-150 overflow-hidden rounded-hero bg-white text-subhead shadow-halo"
	{@attach playOnView((on) => (playing = on))}
	role="img"
	aria-label="The Boreas task directory: every task grouped by status, with its project, the person on it and its pipeline"
>
	<DirectorySide />
	<div
		class="min-w-232 flex-1 px-10 pt-8 [--cols:1.375rem_7.375rem_minmax(0,1fr)_8.625rem_1.875rem_10.75rem_2.125rem_1.125rem]"
	>
		<div class="flex items-start justify-between gap-6">
			<div>
				<div class="text-3xl font-bold tracking-[-0.02em] text-label">All tasks</div>
				<div class="mt-1 text-callout/5 text-label-2">14 tasks · 5 projects</div>
			</div>
			<div
				class="flex h-11 w-100 items-center gap-2.5 rounded-full bg-white ps-4 pe-3 text-callout/5 text-label-4 shadow-edge"
			>
				<Search size={18} />
				Search tasks, projects, people
				<span class="kbd ms-auto">/</span>
			</div>
		</div>
		<div class="mt-5.5 flex items-center gap-2">
			<span class={[FILTER, 'bg-accent-soft font-semibold text-accent-text']}>All 14</span>
			{#each FILTERS as { kind, label, count } (kind)}
				<span class={[FILTER, 'bg-white font-medium text-label-code shadow-edge']}>
					<StatusGlyph {kind} size={16} />
					{label}
					{@render tally(kind, count)}
				</span>
			{/each}
		</div>
		<div
			class="mt-4.5 grid h-8 grid-cols-(--cols) items-center gap-x-3.5 px-5 text-caption/none font-semibold text-label-3"
		>
			{#each HEADS as head, at (at)}
				<span class={[head === 'Updated' && 'text-end']}>{head}</span>
			{/each}
		</div>
		{#each GROUPS as { kind, label, count, rows }, at (kind)}
			<div
				class={[
					'flex h-10 items-center gap-2.5 px-1 text-callout/none font-semibold text-label',
					at > 0 && 'mt-3.5'
				]}
			>
				<StatusGlyph {kind} />
				{label}
				<span class="font-medium text-label-3">{@render tally(kind, count)}</span>
			</div>
			<div class="card">
				{#each rows as row (row.id)}
					{@const now = live[row.id]}
					<DirectoryRow
						{...row}
						status={now?.ready ? 'ready' : kind}
						pipe={now?.pipe ?? row.pipe}
						flash={now?.ready}
					/>
				{/each}
			</div>
		{/each}
	</div>
	<div
		class="absolute inset-x-0 bottom-0 h-[56%] bg-[linear-gradient(180deg,rgb(255_255_255/0)_0%,rgb(255_255_255/0.45)_36%,rgb(255_255_255/0.86)_66%,#fff_92%)]"
	></div>
</div>
