<script lang="ts">
	import { onMount } from 'svelte';
	import { on } from 'svelte/events';
	import { MediaQuery } from 'svelte/reactivity';

	const disc = $props.id();
	const key = 'boreas-docs-theme';
	const system = new MediaQuery('(prefers-color-scheme: dark)');
	let choice = $state<string>();
	const dark = $derived(choice ? choice === 'dark' : system.current);

	const apply = (theme: string | null) => {
		choice = theme === 'light' || theme === 'dark' ? theme : undefined;
		if (choice) document.documentElement.dataset.theme = choice;
		else delete document.documentElement.dataset.theme;
	};

	onMount(() => {
		choice = document.documentElement.dataset.theme;
		return on(window, 'storage', (event) => {
			if (event.key === key || event.key === null) apply(event.newValue);
		});
	});

	const toggle = () => {
		const theme = dark ? 'light' : 'dark';
		apply(theme);
		try {
			localStorage.setItem(key, theme);
		} catch {
			// The current tab still uses the chosen theme when storage is disabled.
		}
	};
</script>

<button
	type="button"
	role="switch"
	aria-label="Dark mode"
	aria-checked={dark}
	title={dark ? 'Switch to light mode' : 'Switch to dark mode'}
	onclick={toggle}
>
	<svg viewBox="0 0 56 28" width="56" height="28" aria-hidden="true">
		<defs>
			<clipPath id={disc}><circle cx="14" cy="14" r="10.5" /></clipPath>
		</defs>
		<g class="dusk">
			<rect width="56" height="28" fill="#29396f" />
			<g fill="#fff">
				<path d="M13 6q.45 3.55 3.5 4-3.05.45-3.5 4-.45-3.55-3.5-4Q12.55 9.55 13 6Z" />
				<path d="M23 14q.35 2.6 2.6 3-2.25.4-2.6 3-.35-2.6-2.6-3 2.25-.4 2.6-3Z" />
				<circle cx="24" cy="7" r="1" opacity=".7" />
				<circle cx="10" cy="19" r="1" opacity=".8" />
			</g>
		</g>
		<g class="day" fill="#fff">
			<path d="M19 29q0-10 9-10a6.5 6.5 0 0 1 12-2q6-1 8 5v7Z" opacity=".48" />
			<path d="M32 29q0-11 8-11a8 8 0 0 1 16 0v11Z" />
		</g>
		<g class="orb">
			<circle cx="14" cy="14" r="13" fill="#fff" opacity=".25" />
			<circle class="dusk" cx="14" cy="14" r="11" fill="#41538d" />
			<circle cx="14" cy="14" r="10" fill="#fff9df" />
			<circle class="day" cx="14" cy="14" r="8.75" fill="#ffc345" />
			<g clip-path="url(#{disc})">
				<circle class="eclipse" cx="21.75" cy="8.6" r="8.25" fill="#41538d" />
			</g>
		</g>
	</svg>
</button>

<style>
	button {
		/* Match the pre-hydration color scheme, including a saved override. */
		--night: 0;
		display: grid;
		place-items: center;
		flex: none;
		min-block-size: 44px;
		border-radius: 999px;
		cursor: pointer;
	}

	:global(:root[data-theme='dark']) button {
		--night: 1;
	}

	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme])) button {
			--night: 1;
		}
	}

	svg {
		border-radius: inherit;
		background: linear-gradient(#669eef, #b4d8ff);
		outline: 1px solid light-dark(#6986be, #6878b4);
		outline-offset: -1px;
	}

	.dusk {
		opacity: var(--night);
	}

	.day {
		opacity: calc(1 - var(--night));
	}

	.orb {
		transform: translateX(calc(var(--night) * 28px));
	}

	.eclipse {
		transform: translate(calc((1 - var(--night)) * 8px), calc((var(--night) - 1) * 8px));
	}

	@media (hover: hover) and (forced-colors: none) {
		button:hover svg {
			outline-color: light-dark(#3e60a4, #96a9d6);
		}
	}

	@media (prefers-reduced-motion: no-preference) {
		svg {
			transition:
				scale 120ms var(--ease-out),
				outline-color 150ms;
		}

		button:active svg {
			scale: 0.95;
		}

		.orb,
		.eclipse {
			transition: transform 240ms var(--ease-out);
		}

		.dusk,
		.day {
			transition: opacity 180ms ease-out;
		}
	}

	@media (forced-colors: active) {
		svg {
			forced-color-adjust: none;
			outline-color: ButtonText;
		}
	}
</style>
