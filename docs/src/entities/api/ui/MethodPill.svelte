<script lang="ts">
	import type { Method } from '#shared/content';

	let {
		method,
		compact = false,
		solid = false
	}: { method: Method; compact?: boolean; solid?: boolean } = $props();

	const TONE: Record<Method, [string, string]> = {
		GET: ['bg-ready-soft text-ready', 'bg-ready text-canvas'],
		POST: ['bg-info-soft text-info', 'bg-info text-canvas'],
		PUT: ['bg-progress-soft text-progress-text', 'bg-progress text-canvas'],
		PATCH: ['bg-violet-soft text-violet', 'bg-violet text-canvas'],
		DELETE: ['bg-blocked-soft text-blocked', 'bg-blocked text-canvas']
	};
</script>

<span
	class={[
		'inline-flex flex-none items-center justify-center rounded-[0.4375rem] font-mono leading-none font-bold tracking-[0.02em]',
		compact ? 'h-5 px-[0.3125rem] text-[0.65625rem]' : 'h-5.5 px-[0.4375rem] text-[0.6875rem]',
		TONE[method][Number(solid)]
	]}
>
	{#if compact && method === 'DELETE'}
		<abbr title="DELETE" class="no-underline">DEL</abbr>
	{:else}
		{method}
	{/if}
</span>
