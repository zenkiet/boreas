<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Clock from '@lucide/svelte/icons/clock';
	import Compass from '@lucide/svelte/icons/compass';
	import List from '@lucide/svelte/icons/list';
	import Power from '@lucide/svelte/icons/power';
	import RefreshCw from '@lucide/svelte/icons/refresh-cw';
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';

	import { directory } from '#entities/task';
	import type { TaskStatus } from '#shared/api';
	import { PageTop, Skeleton, StatusPage } from '#shared/ui';

	import { closestMatches, copyOf, findTask, kindOf } from '../model/kind.ts';
	import ClosestMatches from './ClosestMatches.svelte';
	import RetryRing from './RetryRing.svelte';
	import TaskContext from './TaskContext.svelte';

	const LOOK = {
		starting: { icon: Clock, tone: 'warn' },
		stopped: { icon: Power, tone: 'neutral' },
		failed: { icon: TriangleAlert, tone: 'bad' },
		missing: { icon: Compass, tone: 'neutral' },
		notfound: { icon: Compass, tone: 'neutral' }
	} as const;

	$effect(() => directory.live());

	const failed = $derived(directory.status === 'error' || (!directory.fresh && !!directory.error));
	const loading = $derived(!directory.fresh && !failed);
	const slug = $derived(page.params.project ?? '');
	const name = $derived(page.params.task ?? '');
	const task = $derived(findTask(directory.tasks, slug, name));
	const kind = $derived(kindOf(directory.projects, slug, task));
	const copy = $derived(copyOf(kind, slug, task?.name ?? name, task?.assignees));
	const outage = $derived(copyOf('error', slug, name));
	const retries = $derived(kind !== 'missing' && kind !== 'notfound');
	const scoped = $derived(kind !== 'notfound');

	let checking = $state(false);
	let first: TaskStatus | undefined;

	const check = () => {
		checking = true;
		location.reload();
	};

	$effect(() => {
		if (!task) return;
		first ??= task.status;
		if (task.status !== 'running' || first === 'running') return;
		first = 'running';
		check();
	});
</script>

<svelte:head>
	<title>
		{loading ? 'Boreas' : `${(failed ? outage : copy).title} · Boreas`}
	</title>
</svelte:head>

{#snippet checkingLine()}
	{#if checking}<p class="text-footnote text-label-3">Checking…</p>{/if}
{/snippet}

{#snippet serverError()}
	<StatusPage icon={TriangleAlert} tone="bad" {...outage} path={page.url.pathname}>
		{#snippet actions()}
			<button type="button" class="btn" onclick={check}><RefreshCw size={16} />Try again</button>
			<a class="btn btn-ghost" href={resolve('/(directory)')}><List size={16} />Browse all tasks</a>
		{/snippet}
		{#snippet extra()}{@render checkingLine()}{/snippet}
	</StatusPage>
{/snippet}

<svelte:boundary failed={serverError}>
	{#if loading}
		<PageTop />
		<div
			class="flex flex-col items-center gap-4 px-5 pt-14 max-sm:px-4 max-sm:pt-8"
			role="status"
			aria-label="Checking the environment"
		>
			<Skeleton class="size-14 rounded-box" />
			<Skeleton class="max-w-full" width="280px" height="34px" />
			<Skeleton class="max-w-full" width="360px" height="20px" />
		</div>
	{:else if failed}
		{@render serverError()}
	{:else}
		<StatusPage
			icon={LOOK[kind].icon}
			tone={LOOK[kind].tone}
			{...copy}
			path={scoped ? `/${slug}/${task?.name ?? name}/` : page.url.pathname}
		>
			{#snippet actions()}
				{#if kind === 'starting'}
					<RetryRing onretry={check} />
				{:else if retries}
					<button type="button" class="btn" onclick={check}>
						<RefreshCw size={16} />Try again
					</button>
				{/if}
				<a
					class={['btn', retries && 'btn-ghost']}
					href={
						scoped ? resolve('/(directory)/[project]', { project: slug }) : resolve('/(directory)')
					}
				>
					<List size={16} />{scoped ? `All tasks in ${slug}` : 'Browse all tasks'}
				</a>
			{/snippet}
			{#snippet extra()}
				{#if retries}{@render checkingLine()}{/if}
				{#if task}
					<TaskContext {task} />
				{:else if kind === 'missing'}
					{const matches = $derived(closestMatches(directory.tasks, slug, name))}
					{#if matches.length}<ClosestMatches tasks={matches} />{/if}
				{/if}
			{/snippet}
		</StatusPage>
	{/if}
</svelte:boundary>
