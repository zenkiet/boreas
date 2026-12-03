<script lang="ts">
	import Check from '@lucide/svelte/icons/check';

	import { SITE } from '#shared/content';
	import { Cloud, docHref, playOnView } from '#shared/ui';
	import { SiteFooter } from '#widgets/site-footer';

	import Backdrop from './Backdrop.svelte';
	import QuickStart from './QuickStart.svelte';

	const title = $props.id();

	const PERKS = ['Self-hosted', 'An API for everything the app does'];

	let playing = $state(false);
</script>

<div class="flex flex-1 flex-col px-3 pt-20 pb-3 nav:px-7 nav:pb-7">
	<div
		class="stage flex min-h-235 flex-1 flex-col shadow-none"
		{@attach playOnView((on) => (playing = on))}
	>
		<Backdrop
			dusk
			height={900}
			hills={420}
			ridge={10}
			stars={[
				[140, 80, 5],
				[360, 150, 3.6],
				[1040, 70, 4.4],
				[1250, 190, 3.4],
				[1180, 380, 5.6],
				[96, 330, 3.8]
			]}
			winds={[
				['M-40 210C200 174 380 254 640 210S1090 144 1430 194', 2],
				['M-40 380C240 346 470 424 740 374S1150 326 1430 366', 1.5],
				['M-40 120C180 100 430 146 680 114S1120 78 1430 106', 1.5]
			]}
		>
			<Cloud class="top-62.5 -left-30 w-130" />
			<Cloud class="top-52.5 -right-35 w-145 -scale-x-100" />
		</Backdrop>
		<section
			class="relative z-2 flex flex-col items-center px-4 pt-20 pb-16 text-center nav:px-6"
			aria-labelledby={title}
		>
			<h2 id={title} class="display max-w-180 text-title2 text-dawn nav:text-title1">
				Give every task its own link.
			</h2>
			<p class="mt-4.5 max-w-140 text-lead text-prose">
				Start Boreas with one command, then follow the guide to open your first task.
			</p>
			<QuickStart {playing} class="mt-8" />
			<div class="mt-7 flex flex-wrap justify-center gap-3">
				<a class="btn btn-lg btn-brand" href={docHref('getting-started')}>Get started</a>
				<a class="btn btn-lg btn-light" href={SITE.repo} rel="external noreferrer">
					View on GitHub
				</a>
			</div>
			<div
				class="mt-5 flex flex-wrap justify-center gap-x-6 gap-y-2 text-subhead font-medium text-prose"
			>
				{#each PERKS as perk (perk)}
					<span class="inline-flex items-center gap-1.5">
						<Check size={16} />
						{perk}
					</span>
				{/each}
			</div>
		</section>
		<SiteFooter class="relative z-2 mx-3 mt-auto mb-3 nav:mx-21 nav:mb-10" />
	</div>
</div>
