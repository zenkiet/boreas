<script lang="ts">
	import { docHref } from '#shared/ui';

	import { reveal } from './reveal.ts';

	const STEPS = [
		{
			title: 'Create a task',
			text: 'Give each change its own task, like Storefront’s web-523.',
			slug: 'getting-started',
			hash: '3-create-a-project-and-a-task'
		},
		{
			title: 'Build in CI',
			text: 'Your pipeline builds a Docker image and pushes it to a registry.',
			slug: 'deploy-from-ci',
			hash: 'before-you-start'
		},
		{
			title: 'Deploy by digest',
			text: 'Send the exact image digest to Boreas. The task pulls that build.',
			slug: 'deploy-from-ci',
			hash: '3-deploy-the-image-you-built'
		},
		{
			title: 'Share the link',
			text: 'Testers bookmark the task URL. The next build opens there too.',
			slug: 'tasks',
			hash: 'make-your-app-work-under-its-app-url'
		}
	];
</script>

<section id="how" class="wrap pt-11 nav:pt-16">
	<h2 class="display text-3xl sm:text-title2">From a change to a test link</h2>
	<ol class="mt-6 grid nav:grid-cols-4" {@attach reveal}>
		{#each STEPS as step, index (step.title)}
			<li
				data-reveal
				class="relative pb-5 before:absolute before:inset-y-0 before:start-3.5 before:w-px before:bg-accent-line last:pb-0 last:before:hidden nav:pe-7 nav:pb-0 nav:before:inset-x-0 nav:before:top-3.5 nav:before:h-px nav:before:w-auto"
			>
				<a
					class="group relative block rounded-ctl ps-11 nav:ps-0 nav:pt-11"
					href="{docHref(step.slug)}#{step.hash}"
				>
					<span
						class="absolute start-0 top-0 grid size-7 place-items-center rounded-full bg-accent-soft text-subhead font-semibold text-accent-text"
					>
						{index + 1}
					</span>
					<h3 class="font-semibold text-label group-hover:text-accent-text group-hover:underline">
						{step.title}
					</h3>
					<p class="mt-1 text-callout">{step.text}</p>
				</a>
			</li>
		{/each}
	</ol>
</section>

<style>
	ol {
		--stagger: 220ms;
		--rise: 0px;
	}

	@media screen and (prefers-reduced-motion: no-preference) {
		li::before {
			transform-origin: top left;
		}

		li:global([data-reveal='pending'])::before {
			scale: 1 0;
		}

		@media (width >= 56.25rem) {
			li:global([data-reveal='pending'])::before {
				scale: 0 1;
			}
		}

		li:global([data-reveal='shown'])::before {
			transition: scale 200ms ease-in-out calc(var(--delay) + 70ms);
		}

		li:global([data-reveal='pending']) span {
			scale: 0.72;
		}

		li:global([data-reveal='shown']) span {
			transition: scale 280ms var(--ease-out) var(--delay);
		}
	}
</style>
