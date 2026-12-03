<script lang="ts">
	import Play from '@lucide/svelte/icons/play';

	import { MethodPill } from '#entities/api';
	import type { ApiOperation } from '#shared/content';

	import CopyButton from './CopyButton.svelte';
	import PathCode from './PathCode.svelte';
	import Playground from './Playground.svelte';

	let { operation }: { operation: ApiOperation } = $props();

	let trying = $state(false);
</script>

<div class="card mt-8 flex flex-wrap items-center gap-1.5 p-1.5">
	<div
		class="flex min-h-10 min-w-0 flex-1 basis-64 items-center gap-2 rounded-row bg-canvas ps-2 pe-1 hairline"
	>
		<MethodPill method={operation.method} />
		<PathCode path={operation.path} class="text-caption/5" />
		<CopyButton text={operation.path} label="Copy path" class="size-7 rounded-ctl" />
	</div>
	<button
		type="button"
		class="btn btn-sm btn-brand gap-1.5 ps-4 pe-3.5"
		aria-haspopup="dialog"
		onclick={() => (trying = true)}
	>
		Try it
		<Play size={14} />
	</button>
</div>

<Playground bind:open={trying} {operation} />
