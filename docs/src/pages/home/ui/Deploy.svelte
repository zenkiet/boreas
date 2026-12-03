<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { docHref, playOnView, Sky, timeline } from '#shared/ui';

	import Columns from './Columns.svelte';
	import DeployCard from './DeployCard.svelte';
	import DeployTerminal from './DeployTerminal.svelte';
	import SectionHead from './SectionHead.svelte';

	const POINTS = [
		{
			title: 'The build you tested is the build that runs',
			text: 'Only an image named by digest is accepted. A tag such as `:latest` is not.'
		},
		{
			title: 'Safe to retry',
			text: 'Sending an image the task already runs changes nothing, so a failed callback can try again.'
		},
		{
			title: 'Progress next to the link',
			text: 'Report build stages and the commit. The team sees them on the task, with logs and live resource use.'
		}
	];

	const HEX = '0123456789abcdef';

	let stage: HTMLElement;
	let link = $state<HTMLElement>();
	let playing = $state(false);
	let progress = $state(1);
	let shown = $state(3);
	let phase = $state<'waiting' | 'pulling' | 'starting' | 'running'>('running');
	let digest = $state('sha256:84688c');
	let shine = $state(false);
	let opened = $state(true);
	let pointer = $state<[number, number]>();

	$effect(() => {
		if (!playing) return;
		return timeline(async (wait) => {
			for (;;) {
				[progress, shown, phase, digest, shine, opened, pointer] = [
					0,
					0,
					'waiting',
					'',
					false,
					false,
					undefined
				];
				await wait(600);
				while (progress < 1) {
					progress = Math.min(1, progress + 0.012);
					await wait(24);
				}
				await wait(300);
				[shown, phase] = [1, 'pulling'];
				for (let frame = 0; frame < 8; frame++) {
					digest = `sha256:${Array.from({ length: 6 }, () => HEX[Math.floor(Math.random() * 16)]).join('')}`;
					await wait(45);
				}
				digest = 'sha256:84688c';
				await wait(900);
				phase = 'starting';
				await wait(900);
				[shown, phase] = [2, 'running'];
				await wait(400);
				[shown, shine] = [3, true];
				await wait(700);
				if (link) {
					const from = stage.getBoundingClientRect();
					const to = link.getBoundingClientRect();
					pointer = [from.width * 0.86, from.height * 0.92];
					await wait(60);
					pointer = [to.left - from.left + to.width * 0.35, to.top - from.top + to.height * 0.6];
				}
				await wait(1000);
				opened = true;
				await wait(3600);
			}
		});
	});
</script>

<section id="features" class="pt-20">
	<div class="wrap">
		<SectionHead title="Deploy from the pipeline you already have.">
			<p class="text-lead">
				CI builds and pushes the image. One call asks Boreas to pull it and run it for the task.
				Boreas runs images; it does not build your code.
			</p>
			<a class="arrow-link mt-4" href={docHref('deploy-from-ci')}>
				Read the deploy guide
				<ArrowRight size={16} />
			</a>
		</SectionHead>
		<div class="@container mt-10">
			<div
				bind:this={stage}
				class="stage flex flex-col p-4 @min-[66rem]:block @min-[66rem]:h-120 @min-[66rem]:p-0"
				role="img"
				aria-label="A pipeline step calls the deploy route with an image digest. Boreas answers, the task turns ready and its link opens the app."
				{@attach playOnView((on) => (playing = on))}
			>
				<Sky soft time="morning" />
				<DeployTerminal
					{progress}
					{shown}
					class="relative h-76.5 w-150 max-w-full @min-[66rem]:absolute @min-[66rem]:top-17.5 @min-[66rem]:left-[calc(50%-31.125rem)]"
				/>
				<DeployCard
					{phase}
					{digest}
					{shine}
					bind:link
					class="relative ms-auto -mt-12 w-107 max-w-[calc(100%-1rem)] @min-[66rem]:absolute @min-[66rem]:top-42 @min-[66rem]:left-[calc(50%+4.375rem)] @min-[66rem]:mt-0"
				/>
				<div
					class="preview absolute top-8 left-[calc(50%+11rem)] hidden w-60 overflow-hidden rounded-card bg-white shadow-lift @min-[66rem]:block"
					data-open={opened}
				>
					<div
						class="flex h-7 items-center gap-1 border-b border-sep px-2.5 font-mono text-[0.625rem]/none text-label-3"
					>
						{#each [0, 1, 2] as dot (dot)}
							<span class="size-1.75 rounded-full bg-line"></span>
						{/each}
						<span class="ms-1.5">…/storefront/web-523/</span>
					</div>
					<div class="grid gap-2 p-2.5">
						<span class="flex h-6 items-center rounded-ctl bg-fill-3 px-2 text-caption text-label">
							running shoes
						</span>
						<span class="grid grid-cols-3 gap-1.5">
							{#each [0, 1, 2] as tile (tile)}
								<span class="aspect-square rounded-ctl bg-accent-soft"></span>
							{/each}
						</span>
					</div>
				</div>
				{#if opened && pointer}
					<span
						class="click-ring absolute top-0 left-0 z-4 hidden @min-[66rem]:block"
						style:translate="{pointer[0] - 13}px {pointer[1] - 13}px"
					></span>
				{/if}
				{#if pointer}
					<svg
						class="pointer absolute top-0 left-0 z-5 hidden @min-[66rem]:block"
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
		</div>
		<Columns class="mt-9" items={POINTS} />
	</div>
</section>
