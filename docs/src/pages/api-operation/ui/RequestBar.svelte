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

<div class="@container/request mt-5">
	<div
		class="flex flex-wrap items-center justify-between gap-y-4 border-t border-line @min-[24rem]/request:gap-3 @min-[24rem]/request:border-b @min-[24rem]/request:py-3"
	>
		<div
			class="flex min-h-10 min-w-0 flex-1 basis-full items-center gap-2 border-b border-line py-3 @min-[24rem]/request:basis-0 @min-[24rem]/request:border-0 @min-[24rem]/request:py-0"
		>
			<MethodPill method={operation.method} />
			<PathCode path={operation.path} class="text-footnote/6" />
			<CopyButton text={operation.path} label="Copy path" class="size-9 rounded-ctl" />
		</div>
		<h2 class="text-headline text-label @min-[24rem]/request:hidden">Request</h2>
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
</div>

<Playground bind:open={trying} {operation} />
