<script lang="ts">
	import { page } from '$app/state';

	import { ApiNav } from '#entities/api';
	import { DocNav } from '#entities/doc';
	import { DocsShell } from '#widgets/docs-shell';

	let { data, children } = $props();
</script>

<DocsShell support={data.support}>
	{#snippet sidebar(onpick)}
		{#if page.route.id?.startsWith('/(shell)/docs/api-reference')}
			<ApiNav groups={page.data.apiNav ?? []} {onpick} />
		{:else}
			<DocNav nav={data.nav} {onpick} />
		{/if}
	{/snippet}
	{@render children()}
</DocsShell>
