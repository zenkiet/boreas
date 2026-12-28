<script lang="ts">
	import Moon from '@lucide/svelte/icons/moon';
	import Sun from '@lucide/svelte/icons/sun';
	import { onMount } from 'svelte';
	import { on } from 'svelte/events';
	import { MediaQuery } from 'svelte/reactivity';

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
	class="group grid size-11 shrink-0 cursor-pointer place-items-center rounded-full text-label-2 hover:text-label"
	role="switch"
	aria-label="Dark mode"
	aria-checked={dark}
	title={dark ? 'Switch to light mode' : 'Switch to dark mode'}
	onclick={toggle}
>
	<span
		aria-hidden="true"
		class="grid size-9 place-items-center rounded-full group-hover:bg-fill-2 motion-safe:transition-[background-color,scale] motion-safe:group-active:scale-95"
	>
		<Moon size={20} class="col-start-1 row-start-1 opacity-[calc(1-var(--night))]" />
		<Sun size={20} class="col-start-1 row-start-1 opacity-(--night)" />
	</span>
</button>

<style>
	button {
		/* Use the saved scheme before hydration, falling back to the system preference. */
		--night: 0;
	}

	:global(:root[data-theme='dark']) button {
		--night: 1;
	}

	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme])) button {
			--night: 1;
		}
	}

	@media (prefers-reduced-motion: no-preference) {
		span :global(svg) {
			rotate: calc(var(--night) * 45deg);
			transition:
				opacity 150ms,
				rotate 200ms var(--ease-out);
		}
	}
</style>
