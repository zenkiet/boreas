<script lang="ts">
	import type { ClassValue } from 'svelte/elements';

	let { class: className }: { class?: ClassValue } = $props();

	const WORKS_WITH = [
		'Docker',
		'PostgreSQL',
		'GitHub Actions',
		'Apprise',
		'Slack',
		'ntfy',
		'Sourcebot',
		'S3 storage',
		'Firebase Cloud Messaging'
	];

	const label = `Works with ${WORKS_WITH.slice(0, -1).join(', ')} and ${WORKS_WITH.at(-1)}`;
</script>

<div
	class={['w-full max-w-250 overflow-hidden mask-x-from-92%', className]}
	role="img"
	aria-label={label}
>
	<div class="strip flex w-max" aria-hidden="true">
		{#each [0, 1] as copy (copy)}
			<div class="flex items-center gap-12 pe-12">
				{#each WORKS_WITH as name (name)}
					<span
						class="text-callout/6 font-semibold tracking-[-0.01em] whitespace-nowrap text-prose"
					>
						{name}
					</span>
				{/each}
			</div>
		{/each}
	</div>
</div>
