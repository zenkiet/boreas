<div class="guardian">
	<div class="cape"></div>
</div>

<style>
	/* Stand on the edge of the directory, independently of the sky's aspect ratio. */
	.guardian {
		position: absolute;
		bottom: var(--overlap);
		left: 8%;
		width: clamp(5.25rem, 12.25%, 15rem);
		aspect-ratio: 2 / 3;
		translate: 0 8%;
	}

	@media (width < 40rem) {
		.guardian {
			left: 14%;
			width: min(22%, 5.25rem);
		}
	}

	.guardian::before {
		content: '';
		position: absolute;
		inset: 0;
		background: var(--guardian) center / contain no-repeat;
		mask-image: linear-gradient(black 88%, transparent);
	}

	.cape {
		position: absolute;
		z-index: -1;
		top: 37.5%;
		left: -59.375%;
		width: 100%;
		height: 50%;
		overflow: hidden;
		filter: brightness(calc(1 - 0.22 * var(--night, 0))) hue-rotate(calc(-12deg * var(--night, 0)));
	}

	@media (prefers-reduced-motion: reduce) {
		.cape {
			background: url('../assets/cape-still.webp') center / contain no-repeat;
		}
	}

	@media (prefers-reduced-motion: no-preference) {
		/* 8 by 8 frames of fabric, pinned at the left shoulder. */
		.cape::before {
			content: '';
			display: block;
			width: 800%;
			height: 800%;
			background: url('../assets/cape.webp') center / 100% 100% no-repeat;
			animation:
				column 400ms steps(8) infinite,
				row 3200ms steps(8) infinite;
		}

		/* Only reveal the closed eyelids, following the tilt of the face. */
		.guardian::after {
			content: '';
			position: absolute;
			inset: 12.5% 15.625% 62.5% 21.875%;
			background: url('../assets/blink.webp') center / contain no-repeat;
			mask-image:
				radial-gradient(ellipse 24% 38% at 28% 59%, black 88%, transparent),
				radial-gradient(ellipse 21% 36% at 73% 42%, black 88%, transparent);
			filter: brightness(calc(1 - 0.16 * var(--night, 0))) hue-rotate(calc(9deg * var(--night, 0)));
			animation: blink 12s ease-in-out infinite;
		}
	}

	@keyframes column {
		to {
			translate: -100% 0;
		}
	}

	@keyframes row {
		to {
			transform: translateY(-100%);
		}
	}

	@keyframes blink {
		0%,
		26%,
		28%,
		82%,
		84%,
		100% {
			clip-path: polygon(0 0, 100% 0, 100% 0, 0 0);
		}
		26.7%,
		27.1%,
		82.7%,
		83.1% {
			clip-path: polygon(0 0, 100% 0, 100% 84%, 0 100%);
		}
	}
</style>
