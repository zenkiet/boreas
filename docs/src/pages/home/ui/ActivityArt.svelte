<script lang="ts">
	import CircleX from '@lucide/svelte/icons/circle-x';
	import Users from '@lucide/svelte/icons/users';

	import { StatusGlyph, timeline } from '#shared/ui';

	import Sheet from './Sheet.svelte';
	import SheetRow from './SheetRow.svelte';

	const CHANNELS = ['App feed', 'Slack or ntfy', 'Push'];
	const TASK = 'font-mono text-footnote';
	const AGO = 'ms-auto text-label-3';

	let { play = 0 }: { play?: number } = $props();

	let fresh = $state(false);

	$effect(() => {
		if (!play) return;
		return timeline(async (wait) => {
			fresh = true;
			await wait(2600);
			fresh = false;
		});
	});
</script>

<Sheet class="min-w-96">
	{#snippet head()}
		Activity
		<span class="flex gap-1.5">
			{#each CHANNELS as channel (channel)}
				<span class="pill">{channel}</span>
			{/each}
		</span>
	{/snippet}
	<div class="row-in" data-on={fresh}>
		<div class="overflow-hidden bg-accent-soft/60">
			<SheetRow>
				<StatusGlyph kind="ready" />
				<span>
					<span class={TASK}>web-523</span>
					is ready for testing
				</span>
				<span class={AGO}>now</span>
			</SheetRow>
		</div>
	</div>
	<SheetRow>
		<CircleX size={18} class="text-blocked" />
		<span>
			<span class="font-semibold text-blocked">Build failed</span>
			·
			<span class={TASK}>loy-12</span>
			stopped at Test
		</span>
		<span class={AGO}>1m</span>
	</SheetRow>
	<SheetRow>
		<StatusGlyph kind="ready" />
		<span>
			<span class={TASK}>pay-88</span>
			is ready for testing
		</span>
		<span class={AGO}>4m</span>
	</SheetRow>
	<SheetRow>
		<StatusGlyph kind="deployed" />
		<span>
			<span class={TASK}>ops-31</span>
			deployed
		</span>
		<span class={AGO}>9m</span>
	</SheetRow>
	<SheetRow>
		<Users size={18} class="text-label-3" />
		<span>
			thao was assigned to
			<span class={TASK}>web-523</span>
		</span>
		<span class={AGO}>12m</span>
	</SheetRow>
</Sheet>
