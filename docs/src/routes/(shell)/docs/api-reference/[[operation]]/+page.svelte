<script lang="ts">
	import { ApiOperationPage, ApiOverviewPage } from '#pages/api-operation';

	let { data } = $props();
</script>

{#if data.operation}
	<ApiOperationPage
		operation={data.operation}
		security={data.api.security}
		errors={data.errors}
		previous={data.previous}
		next={data.next}
	/>
{:else}
	<ApiOverviewPage
		headings={data.headings}
		api={data.api}
		tokens={data.tokens}
		errors={data.errors}
		groups={data.apiNav}
	/>
{/if}
