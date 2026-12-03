<script lang="ts">
	import type { Snippet } from 'svelte';

	import { FieldTags } from '#entities/api';
	import type { ApiField } from '#shared/content';

	import { shown } from '../model/text.ts';
	import { FIELD } from './classes.ts';

	let {
		field,
		value = $bindable(''),
		where,
		control
	}: { field: ApiField; value?: string; where?: string; control?: Snippet<[string]> } = $props();

	const id = $props.id();

	const hint = $derived.by(() => {
		if (field.example !== undefined) return shown(field.example);
		if (field.type.includes('[]')) return '[…] as JSON';
		return /^(map|object)/.test(field.type) ? '{…} as JSON' : `enter ${field.name}`;
	});
	const options = $derived(
		field.type.startsWith('boolean')
			? ['true', 'false']
			: field.type.includes('[]')
				? undefined
				: field.enum
	);
</script>

<div
	class="flex flex-col gap-x-6 gap-y-2 border-t border-fill-3 py-3.5 first:border-t-0 sm:flex-row sm:items-start"
>
	<div class="min-w-0 flex-1">
		<div class="flex min-h-5.5 flex-wrap items-center gap-2">
			<label for={id} class="font-mono text-subhead font-semibold break-all text-label">
				{field.name}
			</label>
			<FieldTags type={field.type} {where} required={field.required} />
		</div>
		{#if field.description}
			<p class="mt-1.5 text-footnote/5 text-label-2">{field.description}</p>
		{/if}
	</div>
	<div class="flex-none sm:w-75">
		{#if control}
			{@render control(id)}
		{:else if options}
			<select {id} bind:value class={FIELD}>
				<option value="">not set</option>
				{#each options as option (option)}<option>{option}</option>{/each}
			</select>
		{:else}
			<input
				{id}
				bind:value
				type="text"
				placeholder={hint}
				spellcheck="false"
				autocomplete="off"
				class={FIELD}
			/>
		{/if}
	</div>
</div>
