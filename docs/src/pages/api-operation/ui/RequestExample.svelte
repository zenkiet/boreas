<script lang="ts">
	import type { ApiOperation } from '#shared/content';
	import { docHref } from '#shared/ui';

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
	class="max-h-85 @[56rem]:max-h-[36dvh]"
	role="tabpanel"
	aria-labelledby="{uid}-{shown.id}"
>
	{#snippet head()}
		<Tabs id={uid} label="Request example language" items={all} bind:value={language} />
	{/snippet}
</CodeBlock>
{#if operation.deployCommand && language === 'curl'}
	<p class="my-3 text-footnote/5">
		Set <code>DIGEST</code> to the <code>sha256:…</code> value from your build.
		<a
			class="font-medium text-accent-text hover:underline"
			href="{docHref('deploy-from-ci')}#3-deploy-the-image-you-built"
		>
			See the CI guide
		</a>
	</p>
{/if}
