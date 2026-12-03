<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import type { ClassValue } from 'svelte/elements';

	import { copyText } from '#shared/lib';

	let {
		text,
		label,
		class: className
	}: { text: string; label: string; class?: ClassValue } = $props();

	const MESSAGE = { idle: '', copied: 'Copied', failed: 'Copy failed' };

	let result = $state<keyof typeof MESSAGE>('idle');
	let timer: ReturnType<typeof setTimeout>;

	const copy = () =>
		copyText(text).then((done) => {
			clearTimeout(timer);
			result = done ? 'copied' : 'failed';
			timer = setTimeout(() => (result = 'idle'), 2000);
		});
</script>

<span class={['text-caption', result === 'failed' ? 'text-blocked' : 'text-label-2']} role="status">
	{MESSAGE[result]}
</span>
<button type="button" class={['icon-btn flex-none', className]} aria-label={label} onclick={copy}>
	{#if result === 'copied'}<Check size={16} class="text-ready" />{:else}<Copy size={16} />{/if}
</button>
