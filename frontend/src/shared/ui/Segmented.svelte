<script lang="ts" generics="T extends string">
	import type { LucideIcon } from '@lucide/svelte';
	import type { Attachment } from 'svelte/attachments';

	interface Option {
		value: T;
		label: string;
		icon?: LucideIcon;
	}

	let {
		options,
		value = $bindable(),
		label,
		iconOnly = false
	}: { options: readonly Option[]; value: T; label: string; iconOnly?: boolean } = $props();

	let thumb = $state({ x: 0, w: 0, ready: false });

	const track: Attachment<HTMLElement> = (root) => {
		let measured = false;
		const measure = (animate: boolean) => {
			const active = root.querySelector<HTMLElement>('[aria-pressed="true"]');
			if (!active) return;
			measured = true;
			thumb = { x: active.offsetLeft, w: active.offsetWidth, ready: animate };
		};
		measure(false);
		const ro = new ResizeObserver(() => measure(false));
		ro.observe(root);
		$effect(() => {
			void value;
			measure(measured);
		});
		return () => ro.disconnect();
	};
</script>

<div class="seg" role="group" aria-label={label} {@attach track}>
	{#if thumb.w > 0}
		<span
			class={[
				'seg-thumb',
				thumb.ready &&
					'motion-safe:transition-[transform,width] motion-safe:duration-200 motion-safe:ease-out'
			]}
			style:transform="translateX({thumb.x}px)"
			style:width="{thumb.w}px"
		></span>
	{/if}
	{#each options as item (item.value)}
		<button
			type="button"
			class={['seg-btn', iconOnly && 'w-[34px] px-0']}
			aria-pressed={value === item.value}
			aria-label={iconOnly ? item.label : undefined}
			title={iconOnly ? item.label : undefined}
			onclick={() => {
				if (value !== item.value) value = item.value;
			}}
		>
			{#if item.icon}<item.icon size={16} />{/if}
			{#if !iconOnly}{item.label}{/if}
		</button>
	{/each}
</div>
