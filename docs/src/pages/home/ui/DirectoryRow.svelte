<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import CircleX from '@lucide/svelte/icons/circle-x';

	import { StatusGlyph } from '#shared/ui';

	import type { Pipe, Row } from '../model/directory.ts';
	import Avatar from './Avatar.svelte';

	let {
		status,
		id,
		text,
		project,
		person,
		pipe,
		time,
		flash = false
	}: Row & { status: 'blocked' | 'progress' | 'ready'; flash?: boolean } = $props();

	const TONE: Record<Pipe['kind'], string> = {
		failed: 'font-semibold text-blocked',
		idle: 'font-medium text-label-3',
		running: 'font-medium text-prose',
		deployed: 'font-semibold text-ready'
	};
</script>

<div
	class={[
		'grid h-14 grid-cols-(--cols) items-center gap-x-3.5 border-fill-3 px-5 not-first:border-t',
		flash && 'row-flash'
	]}
>
	<StatusGlyph kind={status} />
	<span class="font-mono text-subhead/none font-semibold whitespace-nowrap text-label">{id}</span>
	<span class="truncate text-callout/5 text-label-code">{text}</span>
	<span
		class="inline-flex h-6.5 items-center justify-self-start rounded-ctl bg-fill-3 px-2.25 text-footnote/none font-medium whitespace-nowrap text-prose"
	>
		{project}
	</span>
	<Avatar color={person.color}>{person.initial}</Avatar>
	<span class={['flex items-center gap-2 text-subhead/none whitespace-nowrap', TONE[pipe.kind]]}>
		{#if pipe.kind === 'failed'}
			<CircleX size={18} />
		{:else}
			<StatusGlyph kind={pipe.kind} />
		{/if}
		{pipe.label}
	</span>
	<span class="text-end text-footnote/5 text-label-3">{time}</span>
	<ArrowUpRight size={16} class="text-label-3" />
</div>
