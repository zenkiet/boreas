<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Kanban from '@lucide/svelte/icons/kanban';
	import List from '@lucide/svelte/icons/list';
	import Search from '@lucide/svelte/icons/search';
	import X from '@lucide/svelte/icons/x';
	import { tick } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { MediaQuery } from 'svelte/reactivity';

	import { StatusGlyph } from '#shared/ui';

	import { ALL, PROJECTS, STATUSES, taskPath } from '../model/directory.ts';
	import DirectoryRow from './DirectoryRow.svelte';
	import DirectorySide from './DirectorySide.svelte';
	import { reveal } from './reveal.ts';

	const VIEWS = [
		{ label: 'List', icon: List },
		{ label: 'Board', icon: Kanban }
	] as const;

	const groupsId = $props.id();
	const mobile = new MediaQuery('screen and (width < 36rem) and (scripting: enabled)');
	const motion = new MediaQuery('(prefers-reduced-motion: no-preference)');

	let scope = $state.raw(ALL);
	let query = $state('');
	let layout = $state<'Board' | 'List'>('Board');
	let expanded = $state(false);
	let search: HTMLInputElement;
	let step = $state(0);

	// The builds advance together while the preview is in view. Dev status is set by the team.
	const simulateBuilds: Attachment<HTMLElement> = (node) => {
		if (!motion.current) return;
		let timer: number;
		const observer = new IntersectionObserver(([entry]) => {
			window.clearInterval(timer);
			if (entry.isIntersecting) timer = window.setInterval(() => step++, 2000);
		});
		observer.observe(node);
		return () => {
			observer.disconnect();
			window.clearInterval(timer);
		};
	};

	const needle = $derived(query.trim().toLowerCase());
	const unfiltered = $derived(scope === ALL && !needle);
	const folded = $derived(unfiltered && !expanded);
	const matches = $derived(
		scope.tasks.filter((task) =>
			[taskPath(task), task.project.name, task.description, task.person.name].some((text) =>
				text.toLowerCase().includes(needle)
			)
		)
	);
	const groups = $derived(
		STATUSES.map(({ kind, label }) => ({
			kind,
			label,
			tasks: matches.filter((task) => task.status === kind)
		})).filter((group) => group.tasks.length)
	);

	const select = (next: typeof ALL) => {
		scope = next;
		query = '';
	};
</script>

<figure
	class={[
		'directory @container/directory relative mx-auto flex w-[calc(100%-1rem)] max-w-300 overflow-hidden rounded-card bg-canvas text-start sm:w-[92%] sm:rounded-hero lg:w-[86%]',
		{ folded }
	]}
>
	<figcaption class="sr-only">
		Interactive preview of the Boreas task directory with sample data
	</figcaption>
	<DirectorySide {scope} {select} />
	<div class="@container/tasks min-w-0 flex-1 p-4 sm:p-6 lg:p-8">
		<div class="flex flex-wrap items-center justify-between gap-3 sm:gap-4">
			<div
				class="flex w-full flex-wrap items-center justify-between gap-x-2 @min-[36rem]/tasks:block @min-[36rem]/tasks:w-auto"
			>
				<h2 class="flex items-center gap-2 text-xl font-bold tracking-tight text-label sm:text-3xl">
					{scope.name}
					{#if scope !== ALL}
						<button
							type="button"
							class="icon-btn @min-[62rem]/directory:hidden"
							aria-label="Show all tasks"
							onclick={() => select(ALL)}
						>
							<X size={16} />
						</button>
					{/if}
				</h2>
				<p
					class="text-footnote tabular-nums @min-[36rem]/tasks:mt-1 @min-[36rem]/tasks:text-subhead"
					role="status"
				>
					{matches.length} {matches.length === 1 ? 'task' : 'tasks'}
					{#if unfiltered}· {PROJECTS.length} projects{/if}
				</p>
			</div>
			<div class="flex w-full min-w-0 items-center gap-3 @min-[36rem]/tasks:w-auto">
				<label
					class="flex min-h-10 min-w-0 flex-1 items-center gap-2 rounded-ctl bg-canvas px-3 text-label-3 shadow-edge focus-within:ring-2 focus-within:ring-accent-text @min-[36rem]/tasks:w-70"
				>
					<Search size={17} />
					<input
						aria-label="Search sample tasks, projects and people"
						type="search"
						bind:this={search}
						bind:value={query}
						placeholder="Search tasks"
						class="min-w-0 flex-1 py-2.5 text-base text-label placeholder:text-label-3 focus:outline-none sm:py-2 sm:text-subhead"
					/>
				</label>
				<div
					class="hidden items-center gap-0.5 rounded-ctl bg-fill-3 p-0.5 @min-[44rem]/tasks:flex"
					role="group"
					aria-label="Directory layout"
				>
					{#each VIEWS as { label, icon: Icon } (label)}
						<button
							type="button"
							class="grid size-9 cursor-pointer place-items-center rounded-chip text-label-2 hover:text-label aria-pressed:bg-canvas aria-pressed:text-label aria-pressed:shadow-edge"
							aria-label="{label} view"
							aria-pressed={layout === label}
							title="{label} view"
							onclick={() => (layout = label)}
						>
							<Icon size={18} />
						</button>
					{/each}
				</div>
			</div>
		</div>
		{#if groups.length}
			<div
				id={groupsId}
				class={['groups', { board: layout === 'Board' }]}
				{@attach reveal}
				{@attach simulateBuilds}
			>
				{#if layout === 'List'}
					<div
						aria-hidden="true"
						class="hidden grid-cols-(--task-columns) gap-x-3 border-b border-sep px-3 pb-2 text-caption font-medium text-label-3 @min-[44rem]/tasks:grid"
					>
						<span>Task</span>
						<span>Description</span>
						<span>Project</span>
						<span>Assignee</span>
						<span>Pipeline</span>
						<span class="text-end">Updated</span>
					</div>
				{/if}
				{#each groups as { kind, label, tasks }, index (kind)}
					<div class="group-section" inert={mobile.current && folded && index > 0}>
						<h3
							class="flex items-center gap-2 text-subhead font-semibold text-label @min-[32rem]/tasks:px-1"
						>
							<StatusGlyph {kind} size={17} />
							{label}
							<span class="font-medium text-label-3 tabular-nums">{tasks.length}</span>
						</h3>
						<ul>
							{#each tasks as task (task.id)}
								<DirectoryRow {task} {step} board={layout === 'Board'} />
							{/each}
						</ul>
					</div>
				{/each}
			</div>
		{:else}
			<div
				class="mt-6 flex flex-col items-center gap-2 rounded-row border border-dashed border-line py-12 text-subhead"
			>
				<p>No matching tasks</p>
				<button
					type="button"
					class="min-h-11 cursor-pointer rounded-ctl px-3 py-2 font-medium text-accent-text hover:underline"
					onclick={() => {
						query = '';
						search.focus();
					}}
				>
					Clear search
				</button>
			</div>
		{/if}
	</div>
</figure>

{#if unfiltered}
	<div class="more relative hidden justify-center">
		<button
			type="button"
			aria-expanded={expanded}
			aria-controls={groupsId}
			class="group relative flex min-h-11 cursor-pointer scroll-mb-2 items-center gap-1.5 rounded-ctl px-3 text-subhead font-medium text-label-2 hover:text-label"
			onclick={async (event) => {
				const button = event.currentTarget;
				expanded = !expanded;
				await tick();
				button.scrollIntoView({
					block: 'nearest',
					behavior: expanded && motion.current ? 'smooth' : 'auto'
				});
			}}
		>
			{expanded ? 'Show fewer tasks' : `Show all ${ALL.tasks.length} tasks`}
			<ChevronDown
				size={16}
				class="group-aria-expanded:rotate-180 motion-safe:transition-transform"
			/>
		</button>
	</div>
{/if}

<style>
	.directory {
		box-shadow:
			0 0 0 1px var(--app-cast-10),
			0 0 0 5px light-dark(rgb(255 255 255 / 0.44), rgb(184 208 255 / 0.18)),
			0 16px 36px -14px var(--app-cast-20);
	}

	.groups {
		--task-columns: 5.125rem minmax(0, 1fr) 6.5rem 4.75rem 7rem 3.5rem;
		display: grid;
		gap: 1.125rem;
		margin-top: 1.5rem;
	}

	ul {
		margin-top: 0.625rem;
		border-radius: var(--radius-row);
		box-shadow: var(--app-shadow-edge);
	}

	@media screen and (width < 36rem) and (scripting: enabled) {
		.more {
			display: flex;
		}

		.folded .group-section + .group-section {
			height: 4rem;
			overflow: clip;
		}

		.folded :nth-child(n + 3 of .group-section) {
			display: none;
		}

		/* Fade the continuation and the frame into the page, leaving the control clear. */
		.folded + .more {
			margin-top: -1.5rem;
		}

		.folded + .more::before {
			content: '';
			position: absolute;
			inset: -5rem -0.75rem -1.5rem;
			background: linear-gradient(transparent, var(--app-canvas) 55%);
			pointer-events: none;
		}
	}

	@container tasks (width < 32rem) {
		.groups {
			gap: 0.75rem;
			margin-top: 1rem;
		}

		ul {
			margin-top: 0.25rem;
			box-shadow: none;
		}
	}

	@container tasks (32rem <= width < 44rem) {
		ul {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(15rem, 1fr));
		}
	}

	@container tasks (width >= 44rem) {
		.board {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0.875rem;
		}

		.board .group-section {
			padding: 0.875rem 0.5rem 0.5rem;
			background-color: var(--app-surface-2);
			border-radius: var(--radius-card);
		}

		.board ul {
			display: grid;
			gap: 0.625rem;
			box-shadow: none;
		}
	}
</style>
