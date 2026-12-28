<script lang="ts">
	import LoaderCircle from '@lucide/svelte/icons/loader-circle';
	import Play from '@lucide/svelte/icons/play';
	import Square from '@lucide/svelte/icons/square';
	import X from '@lucide/svelte/icons/x';
	import type { Attachment } from 'svelte/attachments';

	import { MethodPill } from '#entities/api';
	import type { ApiOperation } from '#shared/content';
	import { lightDismiss } from '#shared/ui';

	import { Playground, connection } from '../model/playground.svelte.ts';
	import { INPUT } from './classes.ts';
	import PathCode from './PathCode.svelte';
	import PlaygroundForm from './PlaygroundForm.svelte';
	import PlaygroundResult from './PlaygroundResult.svelte';

	let { open = $bindable(false), operation }: { open?: boolean; operation: ApiOperation } =
		$props();

	const play = $derived(new Playground(operation));

	// The dialog goes away with the page and fires no close, so a running stream is stopped here.
	$effect(() => {
		const current = play;
		return () => current.stop();
	});

	const sync: Attachment<HTMLDialogElement> = (dialog) => {
		if (open && !dialog.open) {
			connection.restore();
			dialog.showModal();
		}
		if (!open && dialog.open) dialog.close();
	};

	const close = () => {
		open = false;
		play.stop();
	};

	const act = () => {
		if (play.state === 'reading') play.stop();
		else if (play.state !== 'sending') play.send();
	};
</script>

<dialog
	{@attach sync}
	{@attach lightDismiss}
	closedby="any"
	class="modal fixed inset-x-0 top-3 bottom-auto mx-auto max-h-[calc(100dvh-1.5rem)] w-[min(75rem,calc(100vw-1.5rem))] flex-col overflow-hidden overscroll-contain rounded-3xl bg-canvas shadow-over backdrop:overflow-hidden backdrop:overscroll-contain open:flex sm:top-[min(5dvh,3rem)] sm:max-h-[90dvh] sm:w-[min(75rem,calc(100vw-6rem))]"
	aria-label="Playground: {operation.summary}"
	onclose={close}
>
	<header
		class="flex max-h-[48dvh] flex-none flex-wrap items-center gap-2 overflow-auto border-b border-sep p-3 sm:p-4"
	>
		<div
			class="flex min-h-10 min-w-0 flex-1 basis-72 items-center gap-2 max-sm:basis-[calc(100%-3rem)]"
		>
			<MethodPill method={operation.method} />
			<PathCode path={operation.path} values={play.path} class="text-[0.84375rem]/5" />
		</div>
		<label
			class="flex min-w-0 items-center gap-2 text-footnote/5 font-medium text-prose max-sm:order-1 max-sm:flex-1 max-sm:flex-col max-sm:items-start max-sm:gap-1"
		>
			Server
			<input
				bind:value={() => connection.server, connection.point}
				type="url"
				spellcheck="false"
				autocomplete="off"
				class={[INPUT, 'h-10 w-58 max-w-full rounded-ctl']}
			/>
		</label>
		<button
			type="button"
			class="btn btn-sm btn-brand min-h-10 gap-1.5 aria-disabled:cursor-default aria-disabled:opacity-75 max-sm:order-2 max-sm:self-end sm:min-w-28"
			aria-disabled={play.state === 'sending'}
			onclick={act}
		>
			{#if play.state === 'sending'}
				<LoaderCircle size={16} class="spin" />Sending…
			{:else if play.state === 'reading'}
				<Square size={12} fill="currentColor" />Stop
			{:else}
				Send<Play size={14} />
			{/if}
		</button>
		<button type="button" class="icon-btn" aria-label="Close playground" onclick={close}>
			<X size={18} />
		</button>
	</header>
	<div class="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto p-5 lg:flex-row lg:items-start">
		<div class="min-w-0 lg:flex-3">
			<p class="mb-4 text-subhead text-label-2">
				{operation.summary}. Boreas is self-hosted, so point Server at your own.
			</p>
			<PlaygroundForm {play} />
		</div>
		<div class="min-w-0 lg:sticky lg:top-0 lg:flex-2">
			<PlaygroundResult {play} />
		</div>
	</div>
</dialog>
