<script lang="ts">
	import { asset } from '$app/paths';
	import { page } from '$app/state';
	import Menu from '@lucide/svelte/icons/menu';
	import Search from '@lucide/svelte/icons/search';

	import { DocToc } from '#entities/doc';
	import { SITE } from '#shared/content';
	import { Brand, ThemeSwitch } from '#shared/ui';

	import Sections from './Sections.svelte';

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

	let mod = $state('⌘');
	$effect(() => {
		if (!/Mac|iPhone|iPad/.test(navigator.userAgent)) mod = 'Ctrl ';
	});
</script>

<header class="sticky top-0 z-30 border-b border-sep bg-canvas/95 backdrop-blur-md">
	<div
		class="mx-auto flex h-[calc(var(--bar)-1px)] max-w-[92rem] items-center gap-2 px-3 nav:gap-4 nav:px-7"
	>
		<button
			type="button"
			class="icon-btn nav:hidden"
			aria-label="Open navigation"
			aria-controls="docs-drawer"
			aria-expanded={menu}
			onclick={onmenu}
		>
			<Menu size={19} />
		</button>
		<Brand
			class="shrink-0 nav:me-3 @max-[18rem]/shell:hidden @[74rem]/shell:w-61.5 max-nav:[&_span]:hidden @max-[52rem]/shell:[&_span]:hidden"
		/>
		<Sections />
		{#if page.data.headings?.length}
			<div class="min-w-0 @[74rem]/shell:hidden">
				<DocToc headings={page.data.headings} compact />
			</div>
		{/if}
		<button
			type="button"
			class="icon-btn ms-auto shrink-0 nav:w-9 @[68rem]/shell:[display:flex] @[68rem]/shell:w-57 @[68rem]/shell:gap-2 @[68rem]/shell:bg-surface-2 @[68rem]/shell:ps-3 @[68rem]/shell:pe-2 @[68rem]/shell:text-subhead @[68rem]/shell:hairline @[74rem]/shell:w-74"
			aria-label="Search the docs"
			aria-keyshortcuts="Meta+K Control+K"
			onclick={onsearch}
		>
			<Search size={17} />
			<span class="hidden @[68rem]/shell:inline">Search the docs</span>
			<kbd class="kbd ms-auto hidden @[68rem]/shell:grid">{mod}K</kbd>
		</button>
		<a
			class="hidden text-subhead font-medium hover:text-label @[68rem]/shell:block"
			href={SITE.repo}
			rel="external noreferrer"
		>
			GitHub
		</a>
		<ThemeSwitch />
		{#if onask}
			<button
				type="button"
				class="btn btn-sm btn-light shrink-0 px-2 @[52rem]/shell:px-3"
				aria-label="Ask Bora"
				aria-pressed={asking}
				aria-keyshortcuts="Meta+I Control+I"
				onclick={onask}
			>
				<img src={asset('bora.svg')} alt="" width="20" height="20" class="size-5" />
				<span class="max-nav:hidden @max-[52rem]/shell:hidden">Ask Bora</span>
				<kbd class="kbd @max-[78rem]/shell:hidden">{mod}I</kbd>
			</button>
		{/if}
	</div>
</header>
