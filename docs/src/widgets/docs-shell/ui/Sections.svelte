<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	import { apiHref } from '#entities/api';
	import { docHref } from '#shared/ui';

	let { onpick }: { onpick?: () => void } = $props();

	const tabs = [
		{ label: 'Guides', href: docHref('') },
		{ label: 'API reference', href: apiHref() },
		{ label: 'Changelog', href: resolve('/(shell)/docs/changelog') }
	];
	const current = $derived(
		page.url.pathname.startsWith(tabs[1].href) ? 1 : page.url.pathname === tabs[2].href ? 2 : 0
	);
</script>

<nav
	aria-label="Sections"
	class={
		onpick
			? 'mb-5 flex flex-wrap gap-x-4 border-b border-sep'
			: 'hidden h-full shrink-0 items-stretch gap-5 nav:flex'
	}
>
	{#each tabs as tab, index (tab.href)}
		<a
			href={tab.href}
			aria-current={current === index ? 'page' : undefined}
			onclick={onpick}
			class="flex min-h-11 items-center border-b-2 border-transparent text-subhead font-medium text-label-2 hover:text-label aria-[current]:border-accent-text aria-[current]:font-semibold aria-[current]:text-label"
		>
			{tab.label}
		</a>
	{/each}
</nav>
