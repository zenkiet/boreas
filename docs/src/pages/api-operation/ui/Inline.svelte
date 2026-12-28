<script lang="ts">
	import { inline } from '../model/text.ts';
	import { CHIP } from './classes.ts';

	let { text }: { text: string } = $props();
</script>

{#each inline(text) as part, at (at)}
	{#if part.code}
		<code class={CHIP}>
			{part.text}
		</code>
	{:else}
		{part.text}
	{/if}
{/each}
