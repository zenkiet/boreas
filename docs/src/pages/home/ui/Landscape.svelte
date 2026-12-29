<script lang="ts">
	import Guardian from './Guardian.svelte';
</script>

<div class="sky" aria-hidden="true">
	<div class="clouds"></div>
	<Guardian />
</div>

<style>
	.sky {
		--overlap: clamp(4.75rem, 6vw, 6.5rem);
		--scene: url('../assets/fjord-day.webp');
		--guardian: url('../assets/guardian-day.webp');
		--cloud-opacity: 0.55;
		position: absolute;
		z-index: -1;
		inset: 0 0 calc(-1 * var(--overlap));
		overflow: hidden;
		content-visibility: auto;
		pointer-events: none;
		border-radius: var(--radius-hero);
		background: linear-gradient(light-dark(#88c2ff, #050f2b), light-dark(#dbf1ff, #173979));
	}

	:global(:root[data-theme='dark']) .sky {
		--scene: url('../assets/fjord-night.webp');
		--guardian: url('../assets/guardian-night.webp');
		--night: 1;
		--cloud-opacity: 0.16;
	}

	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme])) .sky {
			--scene: url('../assets/fjord-night.webp');
			--guardian: url('../assets/guardian-night.webp');
			--night: 1;
			--cloud-opacity: 0.16;
		}
	}

	/* Keep the horizon below the buttons even when the introduction wraps. */
	.sky::before {
		content: '';
		position: absolute;
		inset: auto 0 0;
		height: 100%;
		background:
			linear-gradient(
				light-dark(#b8cdff90, #11154020),
				light-dark(#e5f3ff55, transparent) 42%,
				transparent 76%
			),
			var(--scene) center / 100% 100% no-repeat;
	}

	@media (width < 64rem) {
		.sky::before {
			height: clamp(11rem, 56vw, 100%);
			mask-image: linear-gradient(transparent, black 36%);
		}
	}

	.clouds {
		position: absolute;
		inset: 0;
		container-type: inline-size;
		mask-image: linear-gradient(90deg, black 12%, transparent 36% 64%, black 88%);
	}

	.clouds::before,
	.clouds::after {
		content: '';
		position: absolute;
		top: 9%;
		width: clamp(12rem, 26%, 32rem);
		aspect-ratio: 3;
		background: url('../assets/cirrus.webp') center / contain no-repeat;
		opacity: var(--cloud-opacity);
	}

	.clouds::after {
		top: 32%;
		right: 0;
		scale: -1 1;
	}

	@media (width < 40rem) {
		.sky {
			--overlap: 6vw;
		}

		.clouds {
			inset-block-start: 48%;
			mask-image: linear-gradient(90deg, black, transparent 20% 80%, black);
		}
	}

	@media (prefers-reduced-motion: no-preference) {
		.clouds::before,
		.clouds::after {
			inset-inline: 0 auto;
			animation: drift 92s linear -24s infinite;
		}

		.clouds::after {
			animation-duration: 75s;
			animation-delay: -54s;
		}
	}

	@keyframes drift {
		from {
			translate: -100% 0;
		}
		to {
			translate: 100cqw 0;
		}
	}
</style>
