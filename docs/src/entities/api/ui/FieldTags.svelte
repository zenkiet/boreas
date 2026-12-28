<script lang="ts">
	let { type, where, required }: { type: string; where?: string; required: boolean } = $props();
</script>

{#snippet tag(text: string, strong: boolean)}
	<span
		class={[
			'inline-flex min-h-5.5 items-center rounded-chip px-2 text-caption font-medium',
			strong ? 'bg-blocked-soft text-blocked' : 'bg-fill-3 text-label-2'
		]}
	>
		{text}
	</span>
{/snippet}

{@render tag(type, false)}
{#if where}{@render tag(where, false)}{/if}
{#if required}{@render tag('required', true)}{/if}
