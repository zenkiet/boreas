<script lang="ts">
	import Check from '@lucide/svelte/icons/check';

	import { StatusGlyph, timeline } from '#shared/ui';

	import { PEOPLE } from '../model/people.ts';
	import Avatar from './Avatar.svelte';
	import Sheet from './Sheet.svelte';
	import SheetRow from './SheetRow.svelte';

	let { play = 0 }: { play?: number } = $props();

	const ROWS = [
		{ kind: 'progress', label: 'In progress', bg: 'bg-progress-soft', text: 'text-progress-text' },
		{ kind: 'blocked', label: 'Blocked', bg: 'bg-blocked-soft', text: 'text-blocked' },
		{ kind: 'ready', label: 'Ready', bg: 'bg-ready-soft', text: 'text-ready' }
	] as const;

	let pick = $state(2);

	$effect(() => {
		if (!play) return;
		return timeline(async (wait) => {
			for (const next of [0, 1, 2]) {
				pick = next;
				await wait(750);
			}
		});
	});
</script>

<Sheet>
	{#snippet head()}Status{/snippet}
	<div class="relative">
		<span
			class={['pick absolute inset-x-0 top-0 h-11', ROWS[pick].bg]}
			style:translate="0 {pick * 2.75}rem"
		></span>
		{#each ROWS as { kind, label, text }, at (kind)}
			<SheetRow class={['relative', at === pick && ['font-semibold', text]]}>
				<StatusGlyph {kind} />
				{label}
				{#if at === 2 && pick === 2}
					<Check size={16} class="pop ms-auto" />
				{/if}
			</SheetRow>
		{/each}
	</div>
	<SheetRow>
		<span class="text-label-3">Assigned</span>
		<span class="ms-auto flex">
			<Avatar color={PEOPLE.thao.color} class="ring-2 ring-white">{PEOPLE.thao.initial}</Avatar>
			<Avatar color={PEOPLE.minh.color} class="-ms-1.5 ring-2 ring-white">
				{PEOPLE.minh.initial}
			</Avatar>
		</span>
	</SheetRow>
</Sheet>
