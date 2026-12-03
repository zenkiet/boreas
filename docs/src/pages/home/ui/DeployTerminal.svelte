<script lang="ts">
	import type { ClassValue } from 'svelte/elements';
	import { fly } from 'svelte/transition';

	import { cut, lengthOf, type Token } from '../model/typing.ts';

	let {
		progress = 1,
		shown = 3,
		class: className
	}: { progress?: number; shown?: number; class?: ClassValue } = $props();

	const TONE = {
		muted: 'text-icon',
		string: 'text-[#fdba74]',
		flag: 'text-[#a5b4fc]',
		link: 'text-[#7dd3fc]',
		ok: 'text-[#6ee7b7]'
	};

	const PROMPT = '$ ';

	const COMMAND: Token[][] = [
		[['curl -fsS -X POST \\']],
		[['  "$BOREAS_URL/api/v1/projects/storefront/tasks/web-523/deploy" \\', TONE.string]],
		[
			['  '],
			['-H', TONE.flag],
			[' '],
			['"Authorization: Bearer $BOREAS_TOKEN"', TONE.string],
			[' \\']
		],
		[['  '], ['-H', TONE.flag], [' '], ["'Content-Type: application/json'", TONE.string], [' \\']],
		[
			['  '],
			['-d', TONE.flag],
			[' '],
			[`'{"image":"ghcr.io/northwind/storefront@'"$DIGEST"'"}'`, TONE.string]
		]
	];

	const OUTPUT: Token[][] = [
		[['Pulling image, recreating the container…', TONE.muted]],
		[['200', TONE.ok], ['  {"name":"web-523","status":"running"}']],
		[
			['Open ', TONE.muted],
			['https://boreas.example.com/storefront/web-523/', TONE.link]
		]
	];

	const STARTS = COMMAND.map((_, at) => lengthOf(COMMAND.slice(0, at).flat()));
	const TOTAL = lengthOf(COMMAND.flat());

	const typed = $derived(Math.round(progress * TOTAL));
</script>

{#snippet line(tokens: Token[])}
	{#each tokens as [text, tone], at (at)}
		<span class={tone}>{text}</span>
	{/each}
{/snippet}

<div
	class={[
		'overflow-hidden rounded-card bg-ink font-mono text-[0.78125rem]/[1.3125rem] text-line shadow-[0_0_0_1px_rgb(255_255_255/0.06),0_24px_48px_-20px_rgb(11_18_32/0.55)]',
		className
	]}
>
	<div
		class="flex h-9.5 items-center gap-1.5 border-b border-white/8 px-3.5 text-caption/none font-medium text-icon"
	>
		{#each [0, 1, 2] as dot (dot)}
			<span class="size-2.5 rounded-full bg-prose"></span>
		{/each}
		<span class="ms-2.5">deploy.yml · Deploy to Boreas</span>
	</div>
	<div class="px-5 py-4">
		{#each COMMAND as tokens, at (at)}
			{@const left = typed - STARTS[at]}
			<div class="flex h-5.25 whitespace-pre">
				{#if at === 0}
					<span class={TONE.muted}>{PROMPT}</span>
				{/if}
				{@render line(cut(tokens, left))}
				{#if left > 0 && left < lengthOf(tokens)}
					<span class="caret"></span>
				{/if}
			</div>
		{/each}
		{#each OUTPUT as tokens, at (at)}
			<div class={['flex h-5.25 whitespace-pre', at === 0 && 'mt-3.5']}>
				{#if at < shown}
					<span in:fly={{ y: 4, duration: 300 }}>{@render line(tokens)}</span>
				{/if}
			</div>
		{/each}
	</div>
</div>
