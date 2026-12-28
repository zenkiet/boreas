<script lang="ts">
	import CircleX from '@lucide/svelte/icons/circle-x';

	import { StatusGlyph } from '#shared/ui';

	import { taskPath, type Task } from '../model/directory.ts';
	import DirectoryAvatar from './DirectoryAvatar.svelte';

	let { task, step, board }: { task: Task; step: number; board: boolean } = $props();
	const stage = $derived(task.pipeline[step % task.pipeline.length]);

	const TONE = {
		failed: 'text-blocked',
		idle: 'text-label-3',
		running: 'text-prose',
		deployed: 'text-ready'
	};
</script>

<li data-reveal class={['task-row', { board }]}>
	<span class="task-id font-mono text-footnote font-semibold text-label">{task.id}</span>
	<div class="description min-w-0">
		<div class="text-subhead font-medium text-label">{task.description}</div>
		<code class="mt-0.5 block font-mono text-caption wrap-anywhere text-accent-text">
			{taskPath(task)}
		</code>
	</div>
	<span
		class="project justify-self-start rounded-chip bg-fill-3 px-1.5 py-0.5 text-caption font-medium text-prose"
	>
		{task.project.slug}
	</span>
	<span class="assignee flex items-center gap-1.5 text-caption">
		<DirectoryAvatar {...task.person} />
		{task.person.name}
	</span>
	<span class={['pipeline flex items-center gap-1.5 text-footnote tabular-nums', TONE[stage.kind]]}>
		{#if stage.kind === 'failed'}
			<CircleX size={16} />
		{:else}
			<StatusGlyph kind={stage.kind} size={16} />
		{/if}
		{stage.label}
	</span>
	<span class="updated text-end text-caption text-label-3 tabular-nums">
		<span class="sr-only">Updated</span>
		{task.updated}
	</span>
</li>

<style>
	.task-row {
		display: grid;
		grid-template:
			'description description updated' auto
			'assignee pipeline pipeline' auto / auto minmax(0, 1fr) auto;
		gap: 0.375rem;
		align-items: center;
		padding: 0.75rem;
	}

	.task-row:where(:not(:first-child)) {
		border-top: 1px solid var(--app-sep);
	}

	.task-id {
		grid-area: id;
		display: none;
	}

	.description {
		grid-area: description;
	}

	.project {
		grid-area: project;
		display: none;
	}

	.assignee {
		grid-area: assignee;
	}

	.pipeline {
		grid-area: pipeline;
		justify-self: end;
	}

	.updated {
		grid-area: updated;
	}

	@container tasks (width < 32rem) {
		.task-row {
			gap: 0.25rem;
			padding: 0.5rem 0;
		}
	}

	@container tasks (width < 44rem) {
		.description > div {
			font-size: var(--text-callout);
			font-weight: 600;
		}

		.updated {
			align-self: start;
			line-height: 1.25rem;
		}
	}

	@container tasks (32rem <= width < 44rem) {
		.task-row:not(:first-child) {
			border-top: none;
			border-inline-start: 1px solid var(--app-sep);
		}
	}

	@container tasks (width >= 44rem) {
		.task-row:not(.board) {
			grid-template-areas: 'id description project assignee pipeline updated';
			grid-template-columns: var(--task-columns);
			grid-template-rows: auto;
			column-gap: 0.75rem;
			padding: 0.625rem 0.75rem;
		}

		.task-row:not(.board) .task-id,
		.project {
			display: block;
		}

		.task-row:not(.board) .pipeline {
			justify-self: start;
		}

		.board {
			grid-template:
				'project updated' auto
				'description description' auto
				'assignee pipeline' auto / auto 1fr;
			gap: 0.875rem 0.25rem;
			padding: 0.875rem;
			border: none;
			border-radius: var(--radius-row);
			background-color: var(--app-canvas);
			box-shadow: var(--app-shadow-edge);
		}

		.board .description > div {
			font-size: var(--text-callout);
			font-weight: 600;
			line-height: 1.375rem;
		}
	}
</style>
