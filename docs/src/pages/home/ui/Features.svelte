<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';

	import { docHref } from '#shared/ui';

	const GUIDES = [
		[
			'Task links',
			'Serve your app under its own path.',
			'tasks',
			'make-your-app-work-under-its-app-url'
		],
		[
			'Build progress',
			'Show the pipeline stage and commit.',
			'deploy-from-ci',
			'5-report-build-progress'
		],
		[
			'Testing status',
			'Mark work as blocked or ready to test.',
			'tasks',
			'container-status-and-dev-status'
		],
		[
			'Team access',
			'Grant a role on one task or a project.',
			'projects-and-people',
			'project-roles'
		],
		[
			'Notifications',
			'Follow deploys in the app or team chat.',
			'notifications',
			'who-receives-what'
		],
		[
			'Private previews',
			'Protect a task link with a password.',
			'tasks',
			'lock-a-task-with-a-password'
		]
	];
</script>

<section class="wrap mt-11 nav:mt-16">
	<h2 class="display text-3xl sm:text-title2">Working with tasks</h2>
	<ul class="mt-5 grid gap-x-12 sm:grid-cols-2 lg:grid-cols-3">
		{#each GUIDES as [name, text, slug, hash] (name)}
			<li class="border-t border-line">
				<a
					class="group flex items-center justify-between gap-3 py-3.5"
					href="{docHref(slug)}#{hash}"
				>
					<span>
						<span class="block font-semibold text-label group-hover:text-accent-text">{name}</span>
						<span class="mt-1 block text-callout">{text}</span>
					</span>
					<ArrowUpRight
						size={17}
						class="text-label-3 group-hover:text-accent-text motion-safe:transition-transform motion-safe:group-hover:translate-x-0.5 motion-safe:group-hover:-translate-y-0.5"
					/>
				</a>
			</li>
		{/each}
	</ul>
</section>
