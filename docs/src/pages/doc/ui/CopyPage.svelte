<script lang="ts">
	import { page } from '$app/state';
	import Check from '@lucide/svelte/icons/check';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Copy from '@lucide/svelte/icons/copy';
	import FileText from '@lucide/svelte/icons/file-text';
	import MessageSquare from '@lucide/svelte/icons/message-square';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import { markdownPath } from '#shared/content';
	import { copyText } from '#shared/lib';
	import { docHref } from '#shared/ui';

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

	const dismiss: Attachment<HTMLDetailsElement> = (details) => {
		const offClick = on(document, 'click', ({ target }) => {
			if (target instanceof Node && !details.contains(target)) details.open = false;
		});
		const offKey = on(details, 'keydown', ({ key }) => {
			if (key !== 'Escape' || !details.open) return;
			details.open = false;
			details.querySelector('summary')?.focus();
		});
		return () => (offClick(), offKey());
	};
</script>

<div class="flex min-h-9 flex-none items-center rounded-full bg-canvas shadow-edge">
	<button
		type="button"
		class="flex cursor-pointer items-center gap-2 self-stretch rounded-s-full ps-4 pe-3 text-subhead font-medium text-label transition-colors duration-150 hover:bg-surface-2"
		onclick={copy}
	>
		{#if result === 'copied'}<Check size={16} class="text-ready" />{:else}<Copy size={16} />{/if}
		{LABEL[result]}
	</button>
	<span class="sr-only" role="status">{result === 'idle' ? '' : LABEL[result]}</span>
	<details bind:this={menu} {@attach dismiss} class="relative self-stretch border-s border-sep">
		<summary
			class="grid h-full w-9 cursor-pointer list-none place-items-center rounded-e-full text-label-3 transition-colors duration-150 hover:bg-surface-2 hover:text-label [&::-webkit-details-marker]:hidden"
			aria-label="More ways to use this page"
		>
			<ChevronDown size={16} />
		</summary>
		<div class="absolute end-0 top-full z-20 mt-2 w-72 rounded-card bg-canvas p-1.5 shadow-over">
			{#snippet row(Icon: typeof Copy, label: string, hint: string)}
				<Icon size={16} class="text-label-3" />
				<span>
					<span class="block text-subhead font-medium text-label">{label}</span>
					<span class="block text-caption text-label-3">{hint}</span>
				</span>
			{/snippet}
			<button type="button" class="menu-row" onclick={copy}>
				{@render row(Copy, 'Copy page as Markdown', 'For a model or an editor')}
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
