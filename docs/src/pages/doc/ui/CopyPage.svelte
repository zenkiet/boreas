<script lang="ts">
	import { page } from '$app/state';
	import Check from '@lucide/svelte/icons/check';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Copy from '@lucide/svelte/icons/copy';
	import Ellipsis from '@lucide/svelte/icons/ellipsis';
	import FileText from '@lucide/svelte/icons/file-text';
	import MessageSquare from '@lucide/svelte/icons/message-square';

	import { markdownPath } from '#shared/content';
	import { copyText } from '#shared/lib';
	import { dismissMenu, docHref } from '#shared/ui';

	let { slug, markdown }: { slug: string; markdown: string } = $props();

	const LABEL = { idle: 'Copy page', copied: 'Copied', failed: 'Copy failed' };

	let result = $state<keyof typeof LABEL>('idle');
	let timer: ReturnType<typeof setTimeout>;
	let menu: HTMLDetailsElement;

	const twin = $derived(`${docHref(slug || 'index')}.md`);
	const prompt = $derived(
		encodeURIComponent(
			`Read ${page.url.origin}${markdownPath(slug)} so I can ask questions about it.`
		)
	);

	const copy = () =>
		copyText(markdown).then((done) => {
			clearTimeout(timer);
			result = done ? 'copied' : 'failed';
			menu.open = false;
			timer = setTimeout(() => (result = 'idle'), 2000);
		});
</script>

<div class="flex min-h-8 flex-none items-center">
	<button
		type="button"
		class="hidden cursor-pointer items-center gap-1.5 self-stretch rounded-ctl px-2 text-footnote font-medium text-label-2 transition-colors duration-150 hover:bg-surface-2 nav:flex"
		onclick={copy}
	>
		{#if result === 'copied'}<Check size={16} class="text-ready" />{:else}<Copy size={16} />{/if}
		{LABEL[result]}
	</button>
	<span class="text-footnote font-medium text-label-2 nav:sr-only" role="status">
		{result === 'idle' ? '' : LABEL[result]}
	</span>
	<details bind:this={menu} {@attach dismissMenu} class="group relative self-stretch">
		<summary
			class="icon-btn h-full list-none text-label-3 transition-colors duration-150 hover:bg-surface-2 hover:text-label [&::-webkit-details-marker]:hidden"
			aria-label="More ways to use this page"
		>
			<Ellipsis size={20} class="nav:hidden" />
			<ChevronDown
				size={16}
				class="group-open:rotate-180 motion-safe:transition-transform max-nav:hidden"
			/>
		</summary>
		<div
			class="menu-panel absolute end-0 top-full z-20 mt-2 w-[min(18rem,100vw-2.5rem)] rounded-row bg-canvas p-1.5 shadow-over"
		>
			{#snippet row(Icon: typeof Copy, label: string, hint: string)}
				<Icon size={16} class="text-label-3" />
				<span>
					<span class="block text-subhead font-medium text-label">{label}</span>
					<span class="block text-caption text-label-3">{hint}</span>
				</span>
			{/snippet}
			<button type="button" class="menu-row" onclick={copy}>
				{@render row(Copy, 'Copy page as Markdown', 'Paste into an editor')}
			</button>
			<a class="menu-row" href={twin} data-sveltekit-reload>
				{@render row(FileText, 'View as Markdown', 'This page as plain text')}
			</a>
			<a class="menu-row" href="https://claude.ai/new?q={prompt}" rel="external noreferrer">
				{@render row(MessageSquare, 'Open in Claude', 'Ask questions about this page')}
			</a>
			<a class="menu-row" href="https://chatgpt.com/?q={prompt}" rel="external noreferrer">
				{@render row(MessageSquare, 'Open in ChatGPT', 'Ask questions about this page')}
			</a>
		</div>
	</details>
</div>
