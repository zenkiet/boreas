<script lang="ts">
	import type { ApiOperation } from '#shared/content';

	import { samples } from '../model/samples.ts';
	import CodeBlock from './CodeBlock.svelte';
	import Tabs from './Tabs.svelte';

	let { operation }: { operation: ApiOperation } = $props();

	const uid = $props.id();

	let language = $state('curl');

	const all = $derived(samples(operation));
	const shown = $derived(all.find(({ id }) => id === language) ?? all[0]);
</script>

<CodeBlock
	code={shown.code}
	syntax={shown.syntax}
	copy="Copy request example"
	class="max-h-85"
	role="tabpanel"
	aria-labelledby="{uid}-{shown.id}"
>
	{#snippet head()}
		<Tabs id={uid} label="Request example language" items={all} bind:value={language} />
	{/snippet}
</CodeBlock>
