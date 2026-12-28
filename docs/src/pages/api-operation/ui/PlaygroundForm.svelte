<script lang="ts">
	import type { ApiField } from '#shared/content';

	import { connection, type Playground } from '../model/playground.svelte.ts';
	import PlaygroundBody from './PlaygroundBody.svelte';
	import PlaygroundCard from './PlaygroundCard.svelte';
	import PlaygroundField from './PlaygroundField.svelte';

	let { play }: { play: Playground } = $props();

	const AUTH: ApiField = { name: 'Authorization', type: 'string', required: true, description: '' };
</script>

{#snippet inputs(title: string, fields: ApiField[], values: Record<string, string>)}
	{#if fields.length}
		<PlaygroundCard {title}>
			{#each fields as field (field.name)}
				<PlaygroundField {field} bind:value={values[field.name]} />
			{/each}
		</PlaygroundCard>
	{/if}
{/snippet}

{#if play.operation.auth}
	<PlaygroundCard title="Authorization">
		<PlaygroundField field={AUTH} where="header">
			{#snippet control(id)}
				<div
					class="flex min-h-9 items-center rounded-[0.625rem] bg-canvas hairline focus-within:outline-2 focus-within:outline-accent-text"
				>
					<span class="ps-3 text-subhead/none font-medium text-label">Bearer</span>
					<!-- svelte-ignore a11y_autofocus -->
					<input
						{id}
						bind:value={connection.token}
						type="text"
						placeholder="enter bearer token"
						spellcheck="false"
						autocomplete="off"
						autofocus
						class="h-full min-w-0 flex-1 bg-transparent ps-2 pe-3 font-mono text-footnote text-label outline-none placeholder:text-label-4"
					/>
				</div>
			{/snippet}
		</PlaygroundField>
	</PlaygroundCard>
{/if}
{@render inputs('Path', play.operation.pathParams, play.path)}
{@render inputs('Query', play.operation.queryParams, play.query)}
{#if play.operation.body}<PlaygroundBody {play} body={play.operation.body} />{/if}
