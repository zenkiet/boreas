<script lang="ts">
	import { onNavigate } from '$app/navigation';
	import X from '@lucide/svelte/icons/x';
	import type { Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import type { Support } from '#shared/content';
	import { Brand, reducedMotion } from '#shared/ui';

	import { chat, hideChat, loadChat, toggleChat } from '../model/chat.svelte.ts';
	import SearchDialog from './SearchDialog.svelte';
	import Sections from './Sections.svelte';
	import TopBar from './TopBar.svelte';

	let {
		support,
		sidebar,
		children
	}: { support?: Support; sidebar: Snippet<[() => void]>; children: Snippet } = $props();

	let searching = $state(false);
	// The drawer's copy of the sidebar renders on first open, so each page ships it once.
	let opened = $state(false);
	let expanded = $state(false);
	let drawer: HTMLDialogElement;
	let scroller: HTMLElement;
	let sheet: HTMLElement;

	onNavigate((navigation) => {
		if (!document.startViewTransition || reducedMotion()) return;
		if (!navigation.to?.route.id?.startsWith('/(shell)')) return;
		if (navigation.from?.url.pathname === navigation.to.url.pathname) return;
		return new Promise((resolve) => {
			document.startViewTransition(async () => {
				resolve();
				await navigation.complete;
			});
		});
	});

	const shortcuts: Attachment = () =>
		on(window, 'keydown', (event) => {
			if (!(event.metaKey || event.ctrlKey) || event.altKey || event.shiftKey) return;
			const key = event.key.toLowerCase();
			if (key === 'k') searching = !searching;
			// The chat would open behind a modal dialog, out of reach.
			else if (key === 'i' && chat.ready && !document.querySelector('dialog:modal')) toggleChat();
			else return;
			event.preventDefault();
		});

	const widget: Attachment = () => {
		if (!support) return;
		loadChat(support);
		return hideChat;
	};

	const frames = () =>
		new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));

	// The drawer scrolls between two snap stops, the sheet (open) and an empty spacer (closed),
	// so a swipe moves it under the finger and the browser supplies the momentum.
	const openDrawer = async () => {
		opened = true;
		drawer.showModal();
		if (!CSS.supports('scroll-initial-target', 'nearest')) {
			scroller.scrollTo({ left: scroller.offsetWidth, behavior: 'instant' });
			await frames();
		}
		scroller.scrollTo({ left: 0, behavior: 'auto' });
	};

	// A route change can interrupt the slide, so dismiss the dialog immediately on link selection.
	const dismissDrawer = () => {
		drawer.close();
		expanded = false;
	};

	// Keep the slide for Escape, the close button and backdrop clicks.
	const closeDrawer = () => scroller.scrollTo({ left: scroller.offsetWidth, behavior: 'auto' });

	$effect(() => {
		const edge = 1 / innerWidth;
		const observer = new IntersectionObserver(
			(entries) => {
				const ratio = entries.at(-1)?.intersectionRatio ?? 0;
				if (ratio < edge) {
					dismissDrawer();
				} else if (ratio === 1) {
					expanded = true;
					sheet
						.querySelector('li [aria-current="page"]')
						?.scrollIntoView({ block: 'nearest', container: 'nearest' });
				}
			},
			{ root: drawer, threshold: [edge, 1] }
		);
		observer.observe(sheet);
		// The scroll-driven animation overrides this where it runs; Safari supports the timeline
		// but does not drive the backdrop with it, so the scroll position always sets it too.
		const fade = on(scroller, 'scroll', () =>
			drawer.style.setProperty(
				'--drawer-backdrop',
				String(1 - scroller.scrollLeft / sheet.offsetWidth)
			)
		);
		return () => {
			observer.disconnect();
			fade();
		};
	});
</script>

<div
	class={['min-h-dvh @container/shell', chat.open && 'toc:pe-100']}
	{@attach shortcuts}
	{@attach widget}
>
	<a
		href="#content"
		class="sr-only rounded-ctl bg-canvas px-3 py-2 text-subhead font-medium text-label shadow-over focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-50"
	>
		Skip to main content
	</a>
	<TopBar
		asking={chat.open}
		menu={expanded}
		onsearch={() => (searching = true)}
		onask={chat.ready ? toggleChat : undefined}
		onmenu={openDrawer}
	/>
	<div class="mx-auto flex max-w-[92rem] px-5 nav:px-7">
		<aside
			aria-label="Documentation"
			class="sticky top-(--bar) hidden h-[calc(100dvh-var(--bar))] w-58 flex-none overflow-y-auto pe-3.5 pt-7 pb-8 nav:block"
		>
			{@render sidebar(() => {})}
		</aside>
		<main id="content" class="docs-main @container min-w-0 flex-1">{@render children()}</main>
	</div>
</div>

<SearchDialog bind:open={searching} />

<dialog
	bind:this={drawer}
	id="docs-drawer"
	class="drawer"
	aria-label="Navigation"
	oncancel={(event) => {
		if (!event.cancelable) return;
		event.preventDefault();
		closeDrawer();
	}}
	onclick={(event) => {
		if (event.target instanceof Node && !sheet.contains(event.target)) closeDrawer();
	}}
>
	<div bind:this={scroller} class="drawer-scroller">
		<div bind:this={sheet} class="drawer-sheet">
			<div class="mb-6 flex items-center justify-between">
				<Brand />
				<!-- svelte-ignore a11y_autofocus -->
				<button
					type="button"
					class="icon-btn"
					aria-label="Close navigation"
					autofocus
					onclick={closeDrawer}
				>
					<X size={18} />
				</button>
			</div>
			<Sections onpick={dismissDrawer} />
			{#if opened}{@render sidebar(dismissDrawer)}{/if}
		</div>
	</div>
</dialog>

<style>
	@media (width > 600px) {
		:global(iframe[id^='libredesk-widget-']) {
			inset: var(--bar) 0 auto auto !important;
			height: calc(100dvh - var(--bar)) !important;
			border-inline-start: 1px solid var(--app-sep) !important;
			border-radius: 0 !important;
			box-shadow: var(--app-shadow-over) !important;
			transform: none !important;
		}
	}
</style>
