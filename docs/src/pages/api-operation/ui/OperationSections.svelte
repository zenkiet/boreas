<script lang="ts">
	import { FieldRow } from '#entities/api';
	import type { ApiOperation, Table } from '#shared/content';

	import { bodyNote } from '../model/text.ts';
	import { CHIP } from './classes.ts';
	import GuideTable from './GuideTable.svelte';
	import Section from './Section.svelte';

	let {
		operation,
		security,
		errors
	}: { operation: ApiOperation; security: string; errors: Table } = $props();

	const SUB = 'mb-3.5 text-subhead/5.5 text-label-2';

	const ok = $derived(operation.responses.find(({ status }) => status < '300'));
	const failures = $derived({
		head: errors.head,
		rows: operation.responses
			.filter(({ status }) => status >= '400')
			.map(({ status, description }) => [
				status,
				errors.rows.find(([code]) => code === status)?.[1] ?? description
			])
	});
</script>

{#if operation.auth}
	<Section id="authorizations" title="Authorizations">
		<FieldRow
			field={{ name: 'Authorization', type: 'string', required: true, description: security }}
			where="header"
		/>
	</Section>
{/if}
{#if operation.pathParams.length}
	<Section id="path-parameters" title="Path parameters">
		{#each operation.pathParams as field (field.name)}<FieldRow {field} />{/each}
	</Section>
{/if}
{#if operation.queryParams.length}
	<Section id="query-parameters" title="Query parameters">
		{#each operation.queryParams as field (field.name)}<FieldRow {field} />{/each}
	</Section>
{/if}
{#if operation.body}
	<Section id="body" title="Body" note={operation.body.type}>
		{#each operation.body.fields as field (field.name)}
			<FieldRow {field} />
		{:else}
			<p class={SUB}>The body is the file itself.</p>
		{/each}
	</Section>
{/if}
{#if ok}
	<Section id="response" title="Response" note={[ok.status, ok.type].filter(Boolean).join(' · ')}>
		{#if ok.wrapper}
			<p class={SUB}>
				Returns <code class={CHIP}>{ok.wrapper.replace('[]', '')}</code>,
				{ok.wrapper.endsWith('[]') ? 'a list of objects' : 'an object'} with these fields.
			</p>
		{:else if !ok.fields.length}
			<p class={SUB}>{bodyNote(ok.type)}.</p>
		{/if}
		{#each ok.fields as field (field.name)}
			<FieldRow {field} prefix={ok.wrapper ? `${ok.wrapper}.` : ''} />
		{/each}
	</Section>
{/if}
{#if failures.rows.length}
	<Section id="errors" title="Errors" note="application/json">
		<p class={SUB}>
			Errors are JSON, for example <code class={CHIP}>{'{"error":"not found"}'}</code>. Keep
			<code class={CHIP}>curl -f</code>, part of <code class={CHIP}>-fsS</code>, so an HTTP error
			fails the pipeline.
		</p>
		<GuideTable table={failures} coded />
	</Section>
{/if}
