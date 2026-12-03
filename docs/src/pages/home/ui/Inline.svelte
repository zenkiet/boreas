<script lang="ts">
	let { text }: { text: string } = $props();
</script>

{#each text.split('`') as part, at (at)}
	{#if at % 2}
		<code
			class="rounded-chip bg-fill-3 px-1.5 py-0.5 font-mono text-[0.875em]/[1.4] font-medium text-label-code"
		>
			{part}
		</code>
	{:else}
		{part}
	{/if}
{/each}
