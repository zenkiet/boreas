<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	import { StatusGlyph } from '#shared/ui';

	type Phase = 'waiting' | 'pulling' | 'starting' | 'running';

	let {
		phase = 'running',
		digest = 'sha256:84688c',
		shine = false,
		link = $bindable(),
		class: className
	}: {
		phase?: Phase;
		digest?: string;
		shine?: boolean;
		link?: HTMLElement;
		class?: ClassValue;
	} = $props();

	const ROW =
		'grid min-h-11 grid-cols-[4.75rem_minmax(0,1fr)] items-center gap-x-3 border-t border-fill-3 px-5 py-2 text-subhead';
	const VALUE = 'font-mono text-footnote/5';
	const BUILD = {
		waiting: ['idle', 'Waiting'],
		pulling: ['running', 'Pulling image'],
		starting: ['running', 'Starting'],
		running: ['deployed', 'Deployed · just now']
	} as const;

	const ready = $derived(phase === 'running');
</script>

<div class={['card shadow-lift', className]}>
	<div class="flex items-center gap-2.5 px-5 pt-4.5 pb-1">
		<StatusGlyph kind={ready ? 'ready' : 'progress'} />
		<span class="font-mono text-lg/6 font-semibold text-label">web-523</span>
		{#key ready}
			<span
				class={[
					'pill pop ms-auto',
					ready ? 'bg-ready-soft text-ready' : 'bg-progress-soft text-progress-text'
				]}
			>
				{ready ? 'Ready' : 'In progress'}
			</span>
		{/key}
	</div>
	<div class="px-5 pb-3.5 text-callout/6">Faster product search</div>
	<div class={ROW}>
		<span class="text-label-3">App URL</span>
		<span bind:this={link} class={[VALUE, 'relative truncate text-accent-text', shine && 'shine']}>
			boreas.example.com/storefront/web-523/
		</span>
	</div>
	<div class={ROW}>
		<span class="text-label-3">Image</span>
		<span class={[VALUE, digest ? 'text-prose' : 'text-label-4']}>
			{digest || 'Waiting for CI'}
		</span>
	</div>
	<div class={[ROW, 'rounded-b-card']}>
		<span class="text-label-3">Build</span>
		<span
			class={[
				'flex items-center gap-2',
				ready ? 'font-semibold text-ready' : 'font-medium text-label-code'
			]}
		>
			<StatusGlyph kind={BUILD[phase][0]} />
			{BUILD[phase][1]}
		</span>
	</div>
</div>
