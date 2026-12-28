<script lang="ts">
	import type { ApiBody } from '#shared/content';

	import type { Playground } from '../model/playground.svelte.ts';
	import PlaygroundCard from './PlaygroundCard.svelte';
	import PlaygroundField from './PlaygroundField.svelte';
	import Tabs from './Tabs.svelte';

	let { play, body }: { play: Playground; body: ApiBody } = $props();

	const uid = $props.id();

	const MODES = [
		{ id: 'form', label: 'Form' },
		{ id: 'json', label: 'JSON' }
	];
</script>

<PlaygroundCard title="Body">
	{#snippet side()}
		<span class="font-mono text-caption text-label-2 max-sm:hidden">{body.type}</span>
		{#if play.json}
			<Tabs
				id={uid}
				label="Body editor"
				items={MODES}
				segmented
				bind:value={() => play.mode, play.edit}
			/>
		{/if}
	{/snippet}
	{#if !play.json}
		<label class="flex flex-col gap-2 py-3.5 text-footnote/5 text-label-2">
			The body is the file itself.
			<input
				type="file"
				accept={body.type}
				class="text-subhead text-label file:me-3 file:h-9 file:cursor-pointer file:rounded-full file:bg-fill-3 file:px-4 file:font-medium file:text-label"
				onchange={(event) => (play.file = event.currentTarget.files?.[0])}
			/>
		</label>
	{:else if play.mode === 'form'}
		<div role="tabpanel" aria-labelledby="{uid}-form">
			{#each body.fields as field (field.name)}
				<PlaygroundField {field} bind:value={play.form[field.name]} />
			{/each}
		</div>
	{:else}
		<div role="tabpanel" aria-labelledby="{uid}-json">
			<label class="sr-only" for="{uid}-text">Request body as JSON</label>
			<textarea
				id="{uid}-text"
				value={play.draft}
				spellcheck="false"
				class="mt-3.5 mb-2.5 block h-47 w-full resize-y rounded-row bg-surface-2 px-3.5 py-3 font-mono text-footnote/5 whitespace-pre text-label-code hairline focus-visible:outline-offset-0"
				oninput={(event) => play.type(event.currentTarget.value)}
			></textarea>
			<p
				role="status"
				class={['mb-3 text-caption', play.invalid ? 'text-blocked' : 'text-label-3']}
			>
				{play.invalid
					? 'Not valid JSON yet. The request keeps the last valid body.'
					: 'Edits here fill the form fields too.'}
			</p>
		</div>
	{/if}
</PlaygroundCard>
