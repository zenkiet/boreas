<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Star from '@lucide/svelte/icons/star';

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
			<a
				class="group btn btn-lg btn-light relative overflow-hidden"
				href={SITE.repo}
				target="_blank"
				rel="external noreferrer"
			>
				<span
					class="group-hover:opacity-0 group-focus-visible:opacity-0 motion-safe:transition-opacity"
				>
					Star on GitHub
				</span>
				<span
					aria-hidden="true"
					class="thanks absolute inset-0 flex items-center justify-center gap-2 opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 motion-safe:transition-opacity"
				>
					<span class="star relative">
						<Star size={18} fill="#ffcf54" strokeWidth={1.6} />
					</span>
					Thank you!
				</span>
			</a>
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
		/* Keep Inter's x-height ratio when WebKit recalculates from-font on viewport resize. */
		font-size-adjust: calc(1118 / 2048);
		font-variation-settings: 'opsz' 48;
		line-height: 1.04;
		letter-spacing: -0.018em;
	}

	.summary {
		font-size: clamp(1.0625rem, 1.5vw, 1.375rem);
		line-height: 1.45;
	}

	.star {
		color: light-dark(#be7607, #ffe193);
		filter: drop-shadow(0 0 5px #ffbe3559);
	}

	@media (prefers-reduced-motion: no-preference) {
		a:is(:hover, :focus-visible) .thanks {
			background-image: linear-gradient(110deg, transparent 35%, #ffcf5433, transparent 65%);
			background-size: 300% 100%;
			animation: shimmer 750ms ease-out;
		}

		a:is(:hover, :focus-visible) .star::before,
		a:is(:hover, :focus-visible) .star::after {
			content: '✦';
			position: absolute;
			top: -0.4rem;
			right: -0.3rem;
			font-size: 0.625rem;
			scale: 0;
			animation: twinkle 520ms ease-in-out 70ms;
		}

		a:is(:hover, :focus-visible) .star::after {
			inset: auto auto -0.2rem -0.45rem;
			animation-delay: 220ms;
		}
	}

	@keyframes shimmer {
		from {
			background-position: 100% 0;
		}
	}

	@keyframes twinkle {
		50% {
			scale: 1;
		}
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
