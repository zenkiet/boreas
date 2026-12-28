<script lang="ts">
	import type { ApiResponse } from '#shared/content';

	import { bodyNote } from '../model/text.ts';
	import CodeBlock from './CodeBlock.svelte';
	import Tabs from './Tabs.svelte';

	let { responses }: { responses: ApiResponse[] } = $props();

	const uid = $props.id();

	let picked = $state('');

	const shown = $derived(responses.find(({ status }) => status === picked) ?? responses[0]);
	const items = $derived(responses.map(({ status }) => ({ id: status, label: status })));
</script>

<CodeBlock
	code={shown.example === undefined ? bodyNote(shown.type) : JSON.stringify(shown.example, null, 2)}
	syntax={shown.example === undefined ? 'text' : 'json'}
	copy="Copy response example"
	class="max-h-95 @[56rem]:max-h-[32dvh]"
	role="tabpanel"
	aria-labelledby="{uid}-{shown.status}"
>
	{#snippet head()}
		<Tabs
			id={uid}
			label="Response example status"
			{items}
			bind:value={() => shown.status, (status) => (picked = status)}
		>
			{#snippet lead(status)}
				<span
					class={[
						'size-1.5 rounded-full',
						responses.length > 5 && 'hidden',
						status < '300' ? 'bg-ready' : 'bg-blocked'
					]}
				></span>
			{/snippet}
		</Tabs>
		{#if responses.length < 5}
			<span class="hidden text-caption font-normal text-label-3 @[56rem]:block">
				{shown.description}
			</span>
		{/if}
	{/snippet}
</CodeBlock>
