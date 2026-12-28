<script lang="ts">
	type Kind = 'blocked' | 'progress' | 'ready' | 'running' | 'deployed' | 'idle';

	let { kind, size = 18 }: { kind: Kind; size?: number } = $props();
</script>

<svg
	viewBox="0 0 20 20"
	width={size}
	height={size}
	class={['flex-none', kind === 'running' && 'spin']}
	aria-hidden="true"
>
	{#if kind === 'blocked'}
		<circle cx="10" cy="10" r="9" class="fill-blocked" />
		<path d="M6 10h8" class="stroke-canvas" stroke-width="2.4" stroke-linecap="round" />
	{:else if kind === 'progress'}
		<circle cx="10" cy="10" r="8" fill="none" class="stroke-progress" stroke-width="2" />
		<path d="M10 4.5a5.5 5.5 0 0 1 0 11z" class="fill-progress" />
	{:else if kind === 'ready'}
		<circle cx="10" cy="10" r="9" class="fill-ready" />
		<path
			d="m6 10.3 2.7 2.7L14 7.6"
			fill="none"
			class="stroke-canvas"
			stroke-width="2.2"
			stroke-linecap="round"
			stroke-linejoin="round"
		/>
	{:else if kind === 'running'}
		<circle cx="10" cy="10" r="7.5" fill="none" class="stroke-accent-line" stroke-width="2.4" />
		<path
			d="M10 2.5a7.5 7.5 0 0 1 7.5 7.5"
			fill="none"
			class="stroke-accent"
			stroke-width="2.4"
			stroke-linecap="round"
		/>
	{:else if kind === 'deployed'}
		<circle cx="10" cy="10" r="8" fill="none" class="stroke-ready" stroke-width="1.8" />
		<path
			d="m6.3 10.3 2.5 2.5 4.9-5"
			fill="none"
			class="stroke-ready"
			stroke-width="1.8"
			stroke-linecap="round"
			stroke-linejoin="round"
		/>
	{:else}
		<circle
			cx="10"
			cy="10"
			r="8"
			fill="none"
			class="stroke-label-4"
			stroke-width="1.6"
			stroke-dasharray="2.6 2.6"
		/>
	{/if}
</svg>
