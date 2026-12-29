<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { SITE } from '#shared/content';
	import { docHref } from '#shared/ui';

	import Directory from './Directory.svelte';
	import Landscape from './Landscape.svelte';
</script>

<section class="isolate px-3 nav:px-7">
	<div class="intro @container relative px-4 text-center">
		<Landscape />
		<h1 class="display mx-auto max-w-[8em] text-dawn">{SITE.tagline}</h1>
		<p class="summary mx-auto mt-4 max-w-[26em] text-balance sm:mt-5">
			Boreas runs each task in its own Docker container. Deploy a new build and keep the same link.
		</p>
		<div class="mt-5 flex flex-wrap justify-center gap-2.5 sm:mt-7 sm:gap-3">
			<a class="btn btn-lg btn-solid" href={docHref('getting-started')}>
				Get started <ArrowRight class="@max-[20.5rem]:hidden" size={17} />
			</a>
			<a class="btn btn-lg btn-light" href={SITE.repo} rel="external noreferrer">View on GitHub</a>
		</div>
		<p class="mt-3 text-subhead font-medium sm:mt-4 sm:text-callout">
			Self-hosted with Docker Compose
		</p>
	</div>
	<Directory />
</section>

<style>
	.intro {
		padding-block: clamp(2.75rem, 4.5vw, 5.5rem) clamp(5.25rem, 6vw, 7rem);
		color: light-dark(#203954, #dae9ff);
	}

	h1 {
		font-size: clamp(2rem, min(10.5vw, 4vw + 1.25rem), 4.75rem);
		font-variation-settings: 'opsz' 48;
		line-height: 1.04;
		letter-spacing: -0.018em;
	}

	.summary {
		font-size: clamp(1.0625rem, 1.5vw, 1.375rem);
		line-height: 1.45;
	}

	@media (width < 40rem) {
		.intro {
			/* The guardian moves below the text on narrow screens. */
			padding-block: 2.25rem clamp(6.5rem, 30vw, 8rem);
		}
	}

	@container (width < 24.5rem) {
		.btn {
			min-block-size: 2.75rem;
			padding-inline: clamp(0.75rem, 10cqi - 0.875rem, 1.25rem);
			font-size: 0.875rem;
		}
	}

	@container (width < 15.5rem) {
		.btn {
			width: 100%;
			white-space: normal;
		}
	}

	@media (min-width: 64rem) and (max-height: 50rem) {
		.intro {
			padding-block-start: 2.75rem;
		}

		h1 {
			font-size: 4.25rem;
		}
	}
</style>
