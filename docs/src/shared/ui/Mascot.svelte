<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	let {
		mood = 'idle',
		look = [0, 0],
		class: className
	}: {
		mood?: 'idle' | 'think' | 'happy';
		look?: [x: number, y: number];
		class?: ClassValue;
	} = $props();

	const id = $props.id();
	const ref = (name: string) => `url(#${id}-${name})`;
	const SPARKS = [
		[-6, 18, 0],
		[150, -4, 0.15],
		[160, 74, 0.3]
	];
</script>

<div class={['mascot', mood, className]}>
	<svg viewBox="0 0 120 120" class="size-full overflow-visible" aria-hidden="true">
		<defs>
			<path
				id="{id}-shape"
				d="M50 38C70 38 84.5 52.5 84.5 71C84.5 86 72 94 50 94C28 94 15.5 86 15.5 71C15.5 52.5 30 38 50 38Z"
			/>
			<clipPath id="{id}-glass"><use href="#{id}-shape" /></clipPath>
			<radialGradient id="{id}-shell" gradientUnits="userSpaceOnUse" cx="38.96" cy="50.32" r="60">
				<stop offset="0" stop-color="#b3e2ff" />
				<stop offset=".26" stop-color="#5bb6ff" />
				<stop offset=".58" stop-color="#1e8cff" />
				<stop offset=".82" stop-color="#1670f5" />
				<stop offset="1" stop-color="#2b52de" />
			</radialGradient>
			<radialGradient id="{id}-low">
				<stop offset=".2" stop-color="#7fd3ff" stop-opacity=".4" />
				<stop offset="1" stop-color="#7fd3ff" stop-opacity="0" />
			</radialGradient>
			<radialGradient id="{id}-side">
				<stop offset="0" stop-color="#49c6ff" stop-opacity=".6" />
				<stop offset="1" stop-color="#49c6ff" stop-opacity="0" />
			</radialGradient>
			<radialGradient id="{id}-socket">
				<stop offset="0" stop-color="#062a8c" stop-opacity=".3" />
				<stop offset="1" stop-color="#062a8c" stop-opacity="0" />
			</radialGradient>
			<radialGradient id="{id}-shine">
				<stop offset="0" stop-color="#fff" stop-opacity=".8" />
				<stop offset="1" stop-color="#fff" stop-opacity="0" />
			</radialGradient>
			<radialGradient id="{id}-blush">
				<stop offset="0" stop-color="#ff8cc6" stop-opacity=".9" />
				<stop offset="1" stop-color="#ff8cc6" stop-opacity="0" />
			</radialGradient>
			<linearGradient
				id="{id}-rim"
				gradientUnits="userSpaceOnUse"
				x1="22.4"
				y1="52"
				x2="81.05"
				y2="82.8"
			>
				<stop offset=".5" stop-color="#c6f6ff" stop-opacity="0" />
				<stop offset="1" stop-color="#c6f6ff" stop-opacity=".95" />
			</linearGradient>
			<linearGradient id="{id}-edge" gradientUnits="userSpaceOnUse" x1="50" y1="38" x2="50" y2="94">
				<stop offset=".3" stop-color="#1a84f5" />
				<stop offset="1" stop-color="#0a6fe0" />
			</linearGradient>
			<linearGradient
				id="{id}-tuft"
				gradientUnits="userSpaceOnUse"
				x1="47.2"
				y1="43.5"
				x2="61.7"
				y2="21.7"
			>
				<stop offset="0" stop-color="#3399ff" />
				<stop offset="1" stop-color="#8fd3ff" />
			</linearGradient>
			<radialGradient id="{id}-eye" cx=".5" cy=".78" r=".7">
				<stop offset="0" stop-color="#4b8cf5" />
				<stop offset=".5" stop-color="#173a8a" />
				<stop offset="1" stop-color="#07122c" />
			</radialGradient>
			<linearGradient id="{id}-band" x1="0" y1="0" x2="0" y2="1">
				<stop offset="0" stop-color="#fff" />
				<stop offset="1" stop-color="#d6dcff" />
			</linearGradient>
			<linearGradient id="{id}-cup" x1="0" y1="0" x2="1" y2="1">
				<stop offset="0" stop-color="#fff" />
				<stop offset="1" stop-color="#c9d1ff" />
			</linearGradient>
		</defs>
		<g transform="translate(60 60) scale(1.04) translate(-50 -57.25)">
			<g class="body">
				<g class="tuft">
					<path
						d="M45.5 43.8C43.2 33.5 47.8 20.5 60 20.5C68.2 20.5 74.1 29.3 68.2 36C63.7 40.4 56.9 36.5 58.2 30.7C58.4 29.9 60.9 30.2 60.8 31.3C60.1 34.2 63.4 34.5 64.9 32.9C68 29.5 63.1 26.5 60 26.5C52.3 26.5 51.3 36.7 52.5 42.2Z"
						fill="#1a7cf5"
						stroke="#0f6fe8"
						stroke-width="2"
						stroke-linejoin="round"
					/>
					<path
						d="M46.9 43.5C44.8 34.1 48.7 21.7 60 21.7C67.3 21.7 71.9 28.9 66.7 34.7C63.3 38.2 57.6 35.8 58.7 30.8C58.8 30.4 59.9 30.5 59.8 31.1C59 34.6 63.5 35.6 65.6 33.6C68.9 29.8 64.3 24.2 60 24.2C49.9 24.2 48.7 35 50.4 42.7Z"
						fill={ref('tuft')}
					/>
					<path
						d="M47.3 37.8C47.3 33.9 48.4 30 50.8 27C53 24.3 56.2 22.7 59.7 22.6"
						fill="none"
						stroke="#fff"
						stroke-opacity=".75"
						stroke-width="1.1"
						stroke-linecap="round"
					/>
				</g>
				<use href="#{id}-shape" fill={ref('shell')} />
				<g clip-path={ref('glass')}>
					<ellipse cx="50" cy="101" rx="38" ry="12" fill={ref('low')} />
					<ellipse cx="60" cy="80" rx="21" ry="12" fill={ref('side')} />
					<use href="#{id}-shape" fill="none" stroke={ref('rim')} stroke-width="7.2" />
					<use href="#{id}-shape" fill="none" stroke={ref('edge')} stroke-width="4.4" />
					<path
						d="M27.1 49.5C31.4 46 36.8 43.2 42.5 41.5"
						fill="none"
						stroke="#fff"
						stroke-opacity=".7"
						stroke-width="1.2"
						stroke-linecap="round"
					/>
					<ellipse
						cx="39.6"
						cy="51.5"
						rx="15"
						ry="8"
						transform="rotate(-35 39.6 51.5)"
						fill={ref('shine')}
					/>
					<ellipse
						cx="37.7"
						cy="48.6"
						rx="2.7"
						ry="1.5"
						transform="rotate(-35 37.7 48.6)"
						fill="#fff"
					/>
					<path
						d="M13 67.4C12 48.4 29 35.9 50 35.9S88 48.4 87 67.4"
						fill="none"
						stroke="#0b2f86"
						stroke-opacity=".28"
						stroke-width="4.4"
					/>
				</g>
				<g opacity=".62">
					<ellipse cx="29.5" cy="76.5" rx="6.6" ry="3.9" fill={ref('blush')} />
					<ellipse cx="70.5" cy="76.5" rx="6.6" ry="3.9" fill={ref('blush')} />
				</g>
				<ellipse cx="40.7" cy="68.3" rx="6.6" ry="8" fill={ref('socket')} />
				<ellipse cx="60.7" cy="68.3" rx="6.6" ry="8" fill={ref('socket')} />
				<g
					class="look"
					style:translate={mood === 'idle' ? `${look[0] * 2.6}px ${look[1] * 2}px` : undefined}
				>
					<g class="blink">
						<ellipse cx="40" cy="67" rx="4.5" ry="5.9" fill={ref('eye')} />
						<ellipse cx="60" cy="67" rx="4.5" ry="5.9" fill={ref('eye')} />
						<g fill="#fff">
							<circle cx="38.5" cy="64.3" r="1.6" />
							<circle cx="58.5" cy="64.3" r="1.6" />
							<circle cx="41.7" cy="70.3" r=".75" fill-opacity=".8" />
							<circle cx="61.7" cy="70.3" r=".75" fill-opacity=".8" />
						</g>
					</g>
				</g>
				<path
					class="mouth"
					d="M45.6 75.6Q50 79.6 54.4 75.6"
					fill="none"
					stroke="#0b1b3a"
					stroke-width="2.4"
					stroke-linecap="round"
				/>
				<path
					d="M13 66C12 47 29 34.5 50 34.5S88 47 87 66"
					fill="none"
					stroke="#8f9cf0"
					stroke-width="5.6"
					stroke-linecap="round"
				/>
				<path
					d="M13 66C12 47 29 34.5 50 34.5S88 47 87 66"
					fill="none"
					stroke={ref('band')}
					stroke-width="4"
					stroke-linecap="round"
				/>
				<path
					d="M17.4 52.6C23.4 42.4 35 36.5 50 36.5"
					fill="none"
					stroke="#fff"
					stroke-width="1"
					stroke-linecap="round"
				/>
				<path
					d="M14.2 77.6C15 87.4 25.8 91.4 36.6 88.4"
					fill="none"
					stroke="#8f9cf0"
					stroke-width="3.4"
					stroke-linecap="round"
				/>
				<path
					d="M14.2 77.6C15 87.4 25.8 91.4 36.6 88.4"
					fill="none"
					stroke="#fff"
					stroke-width="2"
					stroke-linecap="round"
				/>
				<rect
					x="35"
					y="85.4"
					width="8.4"
					height="5.4"
					rx="2.7"
					transform="rotate(-16 39.2 88.1)"
					fill="#1e1b4b"
				/>
				<circle cx="37.6" cy="87.4" r=".9" fill="#fff" fill-opacity=".6" />
				<g fill={ref('cup')} stroke="#8f9cf0" stroke-width=".8">
					<rect x="7.4" y="58" width="11.2" height="20.4" rx="5.6" />
					<rect x="81.4" y="58" width="11.2" height="20.4" rx="5.6" />
				</g>
				<g fill="#6366f1" fill-opacity=".34">
					<rect x="10.2" y="61.6" width="5.6" height="13.2" rx="2.8" />
					<rect x="84.2" y="61.6" width="5.6" height="13.2" rx="2.8" />
				</g>
			</g>
		</g>
	</svg>
	{#each SPARKS as [x, y, delay] (x)}
		<svg
			class="spark"
			style:left="{x}px"
			style:top="{y}px"
			style:animation-delay="{delay}s"
			viewBox="0 0 16 16"
			aria-hidden="true"
		>
			<path fill="currentColor" d="M8 0Q8 8 16 8Q8 8 8 16Q8 8 0 8Q8 8 8 0Z" />
		</svg>
	{/each}
</div>

<style>
	.mascot {
		position: relative;
	}

	.body,
	.tuft,
	.blink,
	.mouth {
		transform-box: fill-box;
	}

	.body {
		transform-origin: 50% 100%;
	}

	.tuft {
		transform-origin: 20% 100%;
	}

	.blink {
		transform-origin: 50% 50%;
	}

	.mouth {
		transform-origin: 50% 0;
		transition: scale 0.4s var(--ease-spring);
	}

	.look {
		transition: translate 0.18s ease-out;
	}

	.happy .mouth {
		scale: 1.45 1.6;
	}

	.spark {
		position: absolute;
		width: 0.875rem;
		height: 0.875rem;
		opacity: 0;
		color: #fbbf24;
	}

	@media (prefers-reduced-motion: no-preference) {
		:global([data-play='on']) .mascot {
			animation: float 5s ease-in-out infinite;
		}

		:global([data-play='on']) .blink {
			animation: blink 4.4s infinite;
		}

		:global([data-play='on']) .think .tuft {
			animation: tuft 1.1s ease-in-out infinite alternate;
		}

		:global([data-play='on']) .think .look {
			animation: read 2.2s ease-in-out infinite;
		}

		:global([data-play='on']) .happy .body {
			animation: hop 0.9s var(--ease-spring) both;
		}

		:global([data-play='on']) .happy .spark {
			animation: spark 1.1s var(--ease-out) both;
		}
	}

	@keyframes float {
		50% {
			translate: 0 -6px;
		}
	}

	@keyframes blink {
		0%,
		91%,
		100% {
			scale: 1 1;
		}

		94% {
			scale: 1 0.08;
		}
	}

	@keyframes tuft {
		from {
			rotate: -7deg;
		}

		to {
			rotate: 8deg;
		}
	}

	@keyframes read {
		0%,
		100% {
			translate: -2.2px 0.6px;
		}

		50% {
			translate: 2.2px 0.6px;
		}
	}

	@keyframes hop {
		25% {
			translate: 0 2px;
			scale: 1.08 0.9;
		}

		55% {
			translate: 0 -16px;
			scale: 0.95 1.06;
		}
	}

	@keyframes spark {
		40% {
			opacity: 1;
			scale: 1;
		}

		0%,
		100% {
			opacity: 0;
			scale: 0.4;
		}
	}
</style>
