<script lang="ts">
	import { fly } from 'svelte/transition';

	import { StatusGlyph, timeline } from '#shared/ui';

	import Sheet from './Sheet.svelte';
	import SheetRow from './SheetRow.svelte';

	let { play = 0 }: { play?: number } = $props();

	const STAGE = 'font-medium text-label';
	const STATE = 'ms-auto text-label-3';
	const LOG = [
		'02:08:10 level=info msg="page rendered" route=/products',
		'02:08:13 "GET /cart HTTP/1.1" 200'
	];

	let tested = $state(false);

	$effect(() => {
		if (!play) return;
		return timeline(async (wait) => {
			tested = true;
			await wait(3000);
			tested = false;
		});
	});
</script>

<Sheet class="min-w-104">
	{#snippet head()}
		<span class="font-mono">web-523</span>
		<span
			class="inline-flex h-5.5 items-center rounded-chip bg-fill-3 px-1.75 font-mono text-caption/none font-medium text-prose"
		>
			a41c9e2
		</span>
	{/snippet}
	<SheetRow>
		<StatusGlyph kind="deployed" />
		<span class={STAGE}>Build</span>
		<span class={STATE}>Done</span>
	</SheetRow>
	<SheetRow>
		<StatusGlyph kind={tested ? 'deployed' : 'running'} />
		<span class={STAGE}>Test</span>
		<span class="ms-3 me-1 h-1.5 flex-1 overflow-hidden rounded-full bg-fill-3">
			<span
				class="block h-full w-full origin-left rounded-full bg-accent transition-[scale] duration-900 ease-out"
				style:scale="{tested ? 1 : 0.6} 1"
			></span>
		</span>
		<span class="tabular-nums">{tested ? '100%' : '60%'}</span>
	</SheetRow>
	<SheetRow>
		<StatusGlyph kind={tested ? 'running' : 'idle'} />
		<span class={STAGE}>Deploy</span>
		<span class={STATE}>{tested ? 'Deploying' : 'Waiting'}</span>
	</SheetRow>
	<div
		class="border-t border-fill-3 px-4.5 pt-2.5 pb-2 font-mono text-caption/[1.1875rem] whitespace-nowrap text-label-2"
	>
		{#each LOG as entry (entry)}
			<div>{entry}</div>
		{/each}
		{#if tested}
			<div class="text-accent-text" in:fly={{ y: 6, duration: 300 }}>
				02:08:19 deploy started · a41c9e2
			</div>
		{/if}
	</div>
</Sheet>
