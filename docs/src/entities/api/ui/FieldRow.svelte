<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';

	import type { ApiField } from '#shared/content';

	import FieldRow from './FieldRow.svelte';
	import FieldTags from './FieldTags.svelte';

	let {
		field,
		prefix = '',
		where
	}: { field: ApiField; prefix?: string; where?: string } = $props();

	const CHIP =
		'rounded-chip bg-fill-3 px-1.5 py-0.5 font-mono text-[0.78125rem] font-medium break-all text-label-code';

	const inside = $derived(`${prefix}${field.name}${field.type.includes('[]') ? '[]' : ''}.`);
	const example = $derived(
		typeof field.example === 'string' && !field.example.includes('\n')
			? field.example
			: JSON.stringify(field.example)
	);
</script>

<div class="border-t border-fill-3 py-5">
	<div class="flex flex-wrap items-center gap-2">
		<code class="font-mono text-subhead font-semibold break-all text-accent-text">
			{#if prefix}<span class="font-medium text-label-3">{prefix}</span>{/if}{field.name}
		</code>
		<FieldTags type={field.type} {where} required={field.required} />
	</div>
	{#if field.description}
		<p class="mt-2.5 text-subhead/5.5 text-label-2">{field.description}</p>
	{/if}
	{#if field.enum}
		<ul aria-label="Allowed values" class="mt-2.5 flex flex-wrap gap-1.5 text-subhead/5.5">
			{#each field.enum as value (value)}
				<li><code class={CHIP}>{value}</code></li>
			{/each}
		</ul>
	{/if}
	{#if example !== undefined}
		<p class="mt-2.5 text-subhead/5.5 text-label-2">
			Example: <code class={CHIP}>{example}</code>
		</p>
	{/if}
	{#if field.fields}
		<details class="group mt-4 rounded-row hairline">
			<summary
				class="flex cursor-pointer list-none items-center gap-2.5 rounded-row px-3.5 py-3 text-subhead text-label-2 hover:text-label [&::-webkit-details-marker]:hidden"
			>
				<ChevronRight
					size={12}
					class="text-label-3 group-open:rotate-90 motion-safe:transition-transform"
				/>
				<span class="group-open:hidden">Show child attributes</span>
				<span class="hidden group-open:inline">Hide child attributes</span>
			</summary>
			<div class="mx-3.5 border-t border-fill-3 *:first:border-t-0 *:last:pb-4">
				{#each field.fields as child (child.name)}
					<FieldRow field={child} prefix={inside} />
				{/each}
			</div>
		</details>
	{/if}
</div>
