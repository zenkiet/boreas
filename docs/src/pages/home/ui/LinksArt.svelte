<script lang="ts">
	import { timeline } from '#shared/ui';

	import Sheet from './Sheet.svelte';
	import SheetRow from './SheetRow.svelte';

	let { play = 0 }: { play?: number } = $props();

	const LINKS = [
		{ task: 'web-523', text: 'Faster product search' },
		{ task: 'web-519', text: 'Gift cards in the cart' },
		{ task: 'web-512', text: 'Apple Pay at checkout' },
		{ task: 'staging', text: 'Main branch' }
	];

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

{#snippet link(task: string, text: string)}
	<SheetRow>
		<span class="live-dot size-2 flex-none rounded-full bg-ready"></span>
		<span class="font-mono text-footnote/5 text-label">/storefront/{task}/</span>
		<span class="ms-auto text-label-3">{text}</span>
	</SheetRow>
{/snippet}

<Sheet bleed class="min-w-104">
	{#snippet head()}
		Storefront
		<span class="pill">{fresh ? 6 : 5} tasks</span>
	{/snippet}
	<div class="row-in" data-on={fresh}>
		<div class="overflow-hidden bg-accent-soft/60">{@render link('web-531', 'Saved carts')}</div>
	</div>
	{#each LINKS as { task, text } (task)}
		{@render link(task, text)}
	{/each}
</Sheet>
