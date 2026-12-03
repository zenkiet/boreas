<script lang="ts">
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { ResolvedPathname } from '$app/types';
	import Menu from '@lucide/svelte/icons/menu';
	import Search from '@lucide/svelte/icons/search';

	import { SITE } from '#shared/content';
	import { Brand, docHref } from '#shared/ui';

	let {
		asking,
		menu,
		onsearch,
		onask,
		onmenu
	}: {
		asking: boolean;
		menu: boolean;
		onsearch: () => void;
		onask?: () => void;
		onmenu: () => void;
	} = $props();

	// The prerendered hint says ⌘; other platforms read Ctrl once the page runs.
	let mod = $state('⌘');
	$effect(() => {
		if (!/Mac|iPhone|iPad/.test(navigator.userAgent)) mod = 'Ctrl ';
	});

	const onApi = $derived(!!page.route.id?.startsWith('/(shell)/docs/api-reference'));
	const onChangelog = $derived(page.route.id === '/(shell)/docs/changelog');
</script>

{#snippet tab(href: ResolvedPathname, label: string, current: boolean)}
	<a
		{href}
		aria-current={current ? 'page' : undefined}
		class={[
			'relative flex items-center self-stretch text-subhead font-medium transition-colors duration-150 hover:text-label',
			current
				? 'font-semibold text-label after:absolute after:inset-x-0 after:-bottom-px after:rounded-full after:border-b-2 after:border-accent'
				: 'text-label-2'
		]}
	>
		{label}
	</a>
{/snippet}

<header class="sticky top-0 z-30 border-b border-sep bg-canvas/88 backdrop-blur-md">
	<div
		class="mx-auto grid min-h-16 max-w-[92rem] grid-cols-[1fr_auto_1fr] items-center gap-4 px-4 nav:px-8"
	>
		<div class="flex items-center gap-3">
			<Brand />
			<span class="pill">Docs</span>
		</div>
		<button
			type="button"
			class="hidden min-h-9 w-110 max-w-full cursor-pointer items-center gap-2 rounded-row bg-canvas ps-3.5 pe-2 text-subhead text-label-3 hairline transition-shadow duration-150 hover:shadow-[0_0_0_1px_var(--app-cast-20)] nav:flex"
			aria-keyshortcuts="Meta+K Control+K"
			onclick={onsearch}
		>
			<Search size={16} />
			Search the docs
			<kbd class="kbd ms-auto">{mod}K</kbd>
		</button>
		<div class="col-start-3 flex items-center justify-end gap-1">
			<a class="nav-link text-subhead text-label-2 max-nav:hidden" href={resolve('/')}>Home</a>
			<a
				class="nav-link text-subhead text-label-2 max-nav:hidden"
				href={SITE.repo}
				rel="external noreferrer"
			>
				GitHub
			</a>
			<button
				type="button"
				class="icon-btn nav:hidden"
				aria-label="Search the docs"
				onclick={onsearch}
			>
				<Search size={18} />
			</button>
			{#if onask}
				<button
					type="button"
					class="btn btn-sm btn-light ms-1"
					aria-pressed={asking}
					aria-keyshortcuts="Meta+I Control+I"
					onclick={onask}
				>
					<img src={asset('bora.svg')} alt="" width="20" height="20" class="size-5" />
					Ask Bora
					<kbd class="kbd max-nav:hidden">{mod}I</kbd>
				</button>
			{/if}
		</div>
	</div>
	<nav
		aria-label="Sections"
		class="mx-auto flex min-h-12 max-w-[92rem] items-center gap-6 border-t border-sep/60 px-4 nav:px-8"
	>
		<button
			type="button"
			class="icon-btn -ms-2 nav:hidden"
			aria-label="Open navigation"
			aria-controls="docs-drawer"
			aria-expanded={menu}
			onclick={onmenu}
		>
			<Menu size={18} />
		</button>
		{@render tab(docHref(''), 'Guides', !onApi && !onChangelog)}
		{@render tab(resolve('/(shell)/docs/api-reference/[[operation]]', {}), 'API reference', onApi)}
		{@render tab(resolve('/(shell)/docs/changelog'), 'Changelog', onChangelog)}
	</nav>
</header>
