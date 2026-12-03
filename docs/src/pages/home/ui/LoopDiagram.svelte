<script lang="ts">
	import { asset } from '$app/paths';
	import Bell from '@lucide/svelte/icons/bell';
	import Box from '@lucide/svelte/icons/box';
	import GitBranch from '@lucide/svelte/icons/git-branch';
	import Link from '@lucide/svelte/icons/link';
	import Server from '@lucide/svelte/icons/server';
	import Terminal from '@lucide/svelte/icons/terminal';
	import Users from '@lucide/svelte/icons/users';

	import { playOnView, StatusGlyph } from '#shared/ui';

	const NODES = [
		{ label: 'Pipeline builds', icon: GitBranch, x: 70, y: 24, width: 230, turn: -1 },
		{ label: 'Image by digest', icon: Box, x: 493, y: 24, width: 230, turn: 0 },
		{ label: 'Deploy call', icon: Terminal, x: 916, y: 24, width: 230, turn: 1 },
		{ label: 'One container', icon: Server, x: 966, y: 267, width: 230, turn: -1.5 },
		{ label: '/storefront/web-523/', icon: Link, x: 886, y: 510, width: 260, turn: 1, mono: true },
		{ label: 'Testers open it', icon: Users, x: 493, y: 510, width: 230, turn: 0 },
		{ label: 'Marked ready', x: 70, y: 510, width: 230, turn: -1 },
		{ label: 'Team notified', icon: Bell, x: 20, y: 267, width: 230, turn: 1.5 }
	];

	const WIRES = [
		{ d: 'M308 47H485', from: [308, 47], to: [485, 47] },
		{ d: 'M731 47H908', from: [731, 47], to: [908, 47] },
		{
			d: 'M1031 78V150Q1031 166 1047 166H1065Q1081 166 1081 182V259',
			from: [1031, 78],
			to: [1081, 259],
			accent: true
		},
		{
			d: 'M1081 321V394Q1081 410 1065 410H1032Q1016 410 1016 426V502',
			from: [1081, 321],
			to: [1016, 502]
		},
		{ d: 'M878 533H731', from: [878, 533], to: [731, 533] },
		{ d: 'M485 533H308', from: [485, 533], to: [308, 533] },
		{
			d: 'M185 502V426Q185 410 169 410H151Q135 410 135 394V321',
			from: [185, 502],
			to: [135, 321],
			accent: true
		},
		{
			d: 'M135 259V182Q135 166 151 166H169Q185 166 185 150V78',
			from: [135, 259],
			to: [185, 78]
		}
	];

	const LAST = NODES.length - 1;

	const delay = (step: number) => `${(0.2 + step * 0.3).toFixed(1)}s`;
	const rem = (px: number) => `${px / 16}rem`;
</script>

<div class="relative mx-auto mt-14 hidden h-145 w-304 min-[81.25rem]:block" {@attach playOnView()}>
	<svg class="absolute inset-0 size-full" viewBox="0 0 1216 580" aria-hidden="true">
		{#each WIRES as { d, from, to, accent }, step (d)}
			<path
				class="loop-wire"
				fill="none"
				stroke={accent ? '#a5b4fc' : '#cbd5e1'}
				stroke-width="1.5"
				style:--d={delay(step)}
				{d}
			/>
			<path class="loop-beam" pathLength="100" style:--b={step} {d} />
			<circle
				class="loop-dot fill-label"
				cx={from[0]}
				cy={from[1]}
				r="3.5"
				style:--d={delay(step)}
			/>
			<circle
				class="loop-dot fill-label"
				cx={to[0]}
				cy={to[1]}
				r="3.5"
				style:--d={delay(Math.min(step + 1, LAST))}
			/>
		{/each}
	</svg>
	{#each NODES as { label, icon: Icon, x, y, width, turn, mono }, step (label)}
		<div
			class="loop-node absolute flex h-11.5 items-center gap-2.5 rounded-[0.875rem] border border-line bg-white ps-3 pe-4 text-callout/none font-medium whitespace-nowrap text-label-code shadow-[0_1px_2px_var(--app-cast-06)]"
			style:left={rem(x)}
			style:top={rem(y)}
			style:width={rem(width)}
			style:rotate="{turn}deg"
			style:--d={delay(step)}
			style:--j={step}
		>
			<span
				class="grid size-5 flex-none place-items-center rounded-full bg-label text-[0.6875rem]/none font-semibold text-white"
			>
				{step + 1}
			</span>
			{#if Icon}
				<Icon size={20} class="text-label-3" />
			{:else}
				<StatusGlyph kind="ready" size={20} />
			{/if}
			<span class={[mono && 'font-mono text-footnote']}>{label}</span>
		</div>
	{/each}
	<div class="absolute top-37.5 left-79.5 flex w-145 flex-col items-center text-center">
		<img
			src={asset('favicon.svg')}
			alt=""
			width="60"
			height="60"
			loading="lazy"
			class="size-15 rounded-[0.9375rem] shadow-[0_12px_24px_-10px_rgb(0_136_255/0.5)]"
		/>
		<h3 class="display mt-5.5 text-[2.75rem]/12">From first push to ready, on one link.</h3>
		<p class="mt-3.5 max-w-105">
			Each task runs one container. Later deploys keep the same link, so nobody has to ask which
			version is running.
		</p>
	</div>
</div>
<ol
	class="loop-steps relative mx-auto mt-10 grid max-w-104 gap-2 ps-9 min-[81.25rem]:hidden"
	{@attach playOnView()}
>
	{#each NODES as { label, icon: Icon, mono }, step (label)}
		<li
			class="loop-step relative flex h-11 items-center gap-2.5 rounded-[0.875rem] border border-line bg-white px-3.5 text-callout/none font-medium text-label-code shadow-[0_1px_2px_var(--app-cast-06)]"
			style:--j={step}
		>
			<span
				class="absolute -start-9 z-1 grid size-5 place-items-center rounded-full bg-label text-[0.6875rem]/none font-semibold text-white"
			>
				{step + 1}
			</span>
			{#if Icon}
				<Icon size={18} class="text-label-3" />
			{:else}
				<StatusGlyph kind="ready" size={18} />
			{/if}
			<span class={[mono && 'font-mono text-footnote']}>{label}</span>
		</li>
	{/each}
</ol>
