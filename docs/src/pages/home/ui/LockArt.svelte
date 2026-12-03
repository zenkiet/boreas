<script lang="ts">
	import Lock from '@lucide/svelte/icons/lock';
	import LockOpen from '@lucide/svelte/icons/lock-open';

	import { timeline } from '#shared/ui';

	import Sheet from './Sheet.svelte';

	let { play = 0 }: { play?: number } = $props();

	const CONTROL = 'flex h-10 items-center rounded-[0.625rem]';

	let dots = $state(8);
	let open = $state(false);

	$effect(() => {
		if (!play) return;
		return timeline(async (wait) => {
			[dots, open] = [0, false];
			await wait(350);
			while (dots < 8) {
				dots++;
				await wait(90);
			}
			await wait(250);
			open = true;
			await wait(1800);
			open = false;
		});
	});
</script>

<Sheet class="px-5.5 pt-5.5 text-center">
	<span class="inline-grid size-11 place-items-center rounded-row bg-fill-3">
		{#if open}
			<LockOpen size={22} class="pop text-ready" />
		{:else}
			<Lock size={22} />
		{/if}
	</span>
	<div class="mt-3 text-callout font-semibold text-label">
		{open ? 'Preview unlocked' : 'This preview is locked'}
	</div>
	<div class="mt-0.5 text-footnote/5 text-label-2">Enter the task password to open it.</div>
	<div class="mt-4 flex gap-2">
		<span class={[CONTROL, 'flex-1 px-3 tracking-[3px] text-label hairline']}>
			{'•'.repeat(dots)}
		</span>
		<span
			class={[
				CONTROL,
				'px-4 text-subhead/none font-medium text-white transition-colors duration-300',
				open ? 'bg-ready' : 'bg-ink'
			]}
		>
			{open ? 'Opened' : 'Open'}
		</span>
	</div>
</Sheet>
