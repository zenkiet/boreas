<script lang="ts">
	import { SITE } from '#shared/content';
	import { Head } from '#shared/ui';
	import { SiteHeader } from '#widgets/site-header';

	import Apps from './Apps.svelte';
	import Bora from './Bora.svelte';
	import Closing from './Closing.svelte';
	import Deploy from './Deploy.svelte';
	import Faq from './Faq.svelte';
	import Features from './Features.svelte';
	import Hero from './Hero.svelte';
	import How from './How.svelte';
</script>

<Head
	title="{SITE.name}: a separate test environment for every task"
	description={SITE.description}
/>

<div class="home relative flex min-h-dvh flex-col overflow-x-clip">
	<a
		href="#content"
		class="sr-only rounded-ctl bg-canvas px-3 py-2 text-subhead font-medium text-label shadow-over focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-60"
	>
		Skip to main content
	</a>
	<SiteHeader />
	<main id="content">
		<Hero />
		<How />
		<Deploy />
		<Bora />
		<Features />
		<Apps />
		<Faq />
	</main>
	<Closing />
</div>

<style>
	@media (width < 40rem) {
		.home :global(h2.display) {
			font-size: clamp(1.625rem, 7.25vw, 1.875rem);
			line-height: 1.15;
		}

		.home :global(.arrow-link) {
			min-block-size: 2.75rem;
		}
	}

	@media screen and (prefers-reduced-motion: no-preference) {
		main :global([data-reveal='pending']:not(:focus-within)) {
			opacity: 0;
			transform: translateY(var(--rise, 0.5rem));
		}

		main :global([data-reveal='shown']:not(:focus-within)) {
			--delay: calc(var(--order) * var(--stagger, 110ms));
			transition:
				opacity 240ms ease-out var(--delay),
				transform 360ms var(--ease-out) var(--delay);
		}
	}
</style>
