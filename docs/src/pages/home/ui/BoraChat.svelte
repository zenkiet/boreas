<script lang="ts">
	import { asset } from '$app/paths';
	import ArrowUp from '@lucide/svelte/icons/arrow-up';
	import Check from '@lucide/svelte/icons/check';
	import Server from '@lucide/svelte/icons/server';
	import Terminal from '@lucide/svelte/icons/terminal';
	import type { ClassValue } from 'svelte/elements';

	import { StatusGlyph, timeline } from '#shared/ui';

	import Inline from './Inline.svelte';

	type Mood = 'idle' | 'think' | 'happy';

	let {
		playing = false,
		onmood,
		class: className
	}: { playing?: boolean; onmood?: (mood: Mood) => void; class?: ClassValue } = $props();

	const QUESTION = 'Why does pay-91 keep failing?';
	const ANSWER =
		'pay-91 is running, but it cannot reach its database. Its logs show `connection refused` on `payments-db:5432`, and payments-db is stopped.';
	const TOKENS = ANSWER.match(/`[^`]+`[.,]?|\S+/g)!;

	const STEPS = [
		{
			icon: Terminal,
			running: 'Reading the logs of pay-91',
			done: 'Read the logs of pay-91',
			found: 'connection refused'
		},
		{ icon: Server, running: 'Checking payments-db', done: 'Checked payments-db', found: 'stopped' }
	];

	let root: HTMLElement;
	let button = $state<HTMLElement>();
	let typed = $state('');
	let asked = $state(true);
	let step = $state(4);
	let words = $state(TOKENS.length);
	let suggested = $state(true);
	let action = $state<'idle' | 'starting' | 'done'>('done');
	let pressed = $state(false);
	let toast = $state(false);
	let pointer = $state<[number, number]>();

	$effect(() => {
		if (!playing) return;
		const stop = timeline(async (wait) => {
			for (;;) {
				[typed, asked, step, words, suggested, action, pressed, toast, pointer] = [
					'',
					false,
					0,
					0,
					false,
					'idle',
					false,
					false,
					undefined
				];
				onmood?.('idle');
				await wait(700);
				for (let at = 1; at <= QUESTION.length; at++) {
					typed = QUESTION.slice(0, at);
					await wait(32);
				}
				await wait(250);
				[typed, asked] = ['', true];
				await wait(450);
				onmood?.('think');
				for (const next of [1, 2, 3, 4]) {
					step = next;
					await wait(next % 2 ? 1300 : 300);
				}
				for (let at = 1; at <= TOKENS.length; at++) {
					words = at;
					await wait(55);
				}
				onmood?.('happy');
				await wait(400);
				suggested = true;
				await wait(800);
				if (button) {
					const from = root.getBoundingClientRect();
					const to = button.getBoundingClientRect();
					pointer = [from.width * 0.92, from.height * 1.02];
					await wait(60);
					pointer = [to.left - from.left + to.width * 0.55, to.top - from.top + to.height * 0.6];
				}
				await wait(950);
				pressed = true;
				await wait(160);
				[pressed, action] = [false, 'starting'];
				await wait(1000);
				[action, toast, pointer] = ['done', true, undefined];
				await wait(2600);
				toast = false;
				onmood?.('idle');
				await wait(1800);
			}
		});
		return () => {
			stop();
			onmood?.('idle');
		};
	});
</script>

<div
	bind:this={root}
	class={['relative flex flex-col overflow-hidden rounded-card bg-white shadow-lift', className]}
>
	<div class="flex flex-1 flex-col gap-2.5 px-5 pt-5">
		{#if asked}
			<div
				class="arrive self-end rounded-card rounded-se-chip bg-accent px-3.5 py-2.5 text-subhead text-white"
			>
				{QUESTION}
			</div>
		{/if}
		{#if step > 0}
			<div class="arrive flex items-center gap-1.5 text-caption font-semibold text-label-3">
				<img
					src={asset('bora.svg')}
					alt=""
					width="18"
					height="18"
					loading="lazy"
					class="size-4.5"
				/>
				Bora
			</div>
		{/if}
		{#each STEPS as { icon: Icon, running, done, found }, at (running)}
			{@const state = step - at * 2}
			{#if state > 0}
				<div class="arrive flex flex-wrap items-center gap-x-2 text-subhead text-label-code">
					<span class="inline-flex items-center gap-2">
						<Icon size={16} class="text-label-3" />
						<span class={[state === 1 && 'shimmer']}>{state === 1 ? running : done}</span>
					</span>
					{#if state > 1}
						<span class="arrive text-label-3">· {found}</span>
					{/if}
				</div>
			{/if}
		{/each}
		{#if words > 0}
			<p class="mt-1 text-subhead/[1.3125rem] text-label-code">
				<Inline text={TOKENS.slice(0, words).join(' ')} />
			</p>
		{/if}
		{#if suggested}
			<div
				class="arrive mt-0.5 rounded-[0.875rem] bg-surface-2 px-4 py-3.5 inset-ring inset-ring-sep"
			>
				<div class="text-caption font-semibold text-label-3">Suggested</div>
				<div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-2">
					<span
						bind:this={button}
						class={[
							'inline-flex h-9 items-center gap-2 rounded-full px-4 text-subhead/none font-semibold whitespace-nowrap transition-[scale,background-color,color] duration-200',
							action === 'done' ? 'bg-ready-soft text-ready' : 'bg-accent-soft text-accent-text',
							pressed && 'scale-94'
						]}
					>
						{#if action === 'starting'}
							<StatusGlyph kind="running" size={16} />
							Starting
						{:else if action === 'done'}
							<Check size={16} />
							Started
						{:else}
							Start payments-db
						{/if}
					</span>
					<span class="text-footnote text-label-2">
						{action === 'done'
							? 'pay-91 reconnects by itself.'
							: 'Start the database pay-91 is waiting for.'}
					</span>
				</div>
			</div>
		{/if}
	</div>
	<div class="m-3 flex h-12 items-center gap-2.5 rounded-card bg-fill-3 ps-4 pe-2">
		<span class="flex-1 truncate text-subhead">
			{#if typed}
				<span class="text-label">{typed}</span><span class="caret"></span>
			{:else}
				<span class="text-label-4">Ask a follow-up</span>
			{/if}
		</span>
		<span class="grid size-8 place-items-center rounded-[0.625rem] bg-ink text-white">
			<ArrowUp size={16} />
		</span>
	</div>
	{#if toast}
		<div
			class="toast absolute bottom-18 left-1/2 flex items-center gap-2 rounded-row bg-ink px-3.5 py-2 text-footnote whitespace-nowrap text-white"
		>
			<span class="size-2 rounded-full bg-[#4ade80]"></span>
			payments-db is running · pay-91 reconnected
		</div>
	{/if}
	{#if pressed && pointer}
		<span
			class="click-ring absolute top-0 left-0 z-4"
			style:translate="{pointer[0] - 13}px {pointer[1] - 13}px"
		></span>
	{/if}
	{#if pointer}
		<svg
			class="pointer absolute top-0 left-0 z-5 @max-[36rem]:hidden"
			style:translate="{pointer[0]}px {pointer[1]}px"
			width="23"
			height="25"
			viewBox="0 0 23 25"
			aria-hidden="true"
		>
			<path
				class="fill-ink"
				stroke="#fff"
				stroke-width="1.4"
				stroke-linejoin="round"
				d="M3 2.5v17.2l4.7-4.2 3 7 3-1.3-3-6.9h6.4z"
			/>
		</svg>
	{/if}
</div>
