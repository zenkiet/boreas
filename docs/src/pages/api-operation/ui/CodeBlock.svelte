<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue, HTMLAttributes } from 'svelte/elements';

	import { highlight, type Syntax, type Token } from '../model/highlight.ts';
	import CopyButton from './CopyButton.svelte';

	let {
		code,
		syntax,
		copy,
		head,
		class: className,
		...rest
	}: HTMLAttributes<HTMLPreElement> & {
		code: string;
		syntax: Syntax;
		copy: string;
		head: Snippet;
		class?: ClassValue;
	} = $props();

	const TONE: Record<Token['kind'], string> = {
		'': '',
		k: 'text-(color:--code-keyword)',
		s: 'text-(color:--code-string)',
		v: 'text-(color:--code-variable)',
		n: 'text-(color:--code-number)',
		c: 'text-label-4',
		f: 'font-semibold text-label'
	};
</script>

{#snippet part(token: Token)}
	{#if token.kind === 's' && token.text.includes('/')}
		{#each token.text.split('/') as segment, index (index)}
			{#if index}<wbr />/{/if}{segment}
		{/each}
	{:else}
		{token.text}
	{/if}
{/snippet}

<figure class="flex min-h-0 flex-col overflow-hidden rounded-row bg-surface-2 shadow-edge">
	<figcaption
		class="flex min-h-11 flex-none items-center gap-1 border-b border-sep px-2 text-footnote/none font-medium text-label-2"
	>
		{@render head()}
		<CopyButton text={code} label={copy} class="ms-auto" />
	</figcaption>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre
		tabindex="0"
		class={[
			'min-h-0 overflow-auto px-3 py-3.5 font-mono @min-[27rem]:px-4 text-footnote/5 wrap-anywhere whitespace-pre-wrap [tab-size:2] text-label-code',
			className
		]}
		{...rest}
	>{#each highlight(code, syntax) as token, at (at)}<span class={TONE[token.kind]}
				>{@render part(token)}</span
			>{/each}</pre>
</figure>
