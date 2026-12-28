<script lang="ts">
	import { StatusGlyph } from '#shared/ui';

	import type { Playground } from '../model/playground.svelte.ts';
	import CodeBlock from './CodeBlock.svelte';

	let { play }: { play: Playground } = $props();

	const EMPTY =
		'flex min-h-24 items-center justify-center gap-2.5 rounded-card border border-dashed border-line p-4 text-center text-subhead text-label-3';
</script>

<CodeBlock code={play.command} syntax="sh" copy="Copy request">
	{#snippet head()}
		<span class="ps-2">cURL</span>
		<span class="text-caption font-normal text-label-3">Rebuilt as you type</span>
	{/snippet}
</CodeBlock>

<div class="mt-4">
	{#if play.state === 'idle'}
		<p class={EMPTY}>Send the request to see the response here.</p>
	{:else if play.state === 'sending'}
		<p class={EMPTY} role="status"><StatusGlyph kind="running" />Sending…</p>
	{:else if play.state === 'failed'}
		<div
			role="alert"
			class="rounded-card border border-blocked/25 bg-blocked-soft px-4.5 py-3.5 text-subhead/5.5 text-blocked"
		>
			<p class="font-semibold">The request did not reach the server.</p>
			<p class="mt-1">
				Check that Server is right and the server is running. A browser also blocks the call when
				the server does not allow cross-origin requests (CORS), or when this page is on HTTPS and
				the server on plain HTTP (mixed content); localhost is exempt from that.
			</p>
		</div>
	{:else}
		<CodeBlock
			code={play.reply.text || (play.state === 'done' ? 'No body' : '')}
			syntax={play.reply.type.includes('json') && play.state === 'done' ? 'json' : 'text'}
			copy="Copy response"
			class="max-h-75"
		>
			{#snippet head()}
				<span
					role="status"
					class={[
						'pill ms-2',
						play.reply.ok ? 'bg-ready-soft text-ready' : 'bg-blocked-soft text-blocked'
					]}
				>
					<StatusGlyph kind={play.reply.ok ? 'ready' : 'blocked'} size={14} />
					{play.reply.label}
				</span>
				<span class="truncate font-mono text-caption font-normal text-label-2">
					{play.reply.type}
				</span>
				<span class="flex-none text-caption font-normal text-label-3">{play.reply.ms} ms</span>
			{/snippet}
		</CodeBlock>
	{/if}
</div>
<p class="mt-3 text-caption text-label-3">
	Send calls your server straight from this browser. The token stays in this page's memory and is
	never stored.
</p>
