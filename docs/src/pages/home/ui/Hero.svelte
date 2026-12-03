<script lang="ts">
	import { SITE } from '#shared/content';
	import { Cloud, docHref, playOnView } from '#shared/ui';

	import Backdrop from './Backdrop.svelte';
	import Directory from './Directory.svelte';
	import Marquee from './Marquee.svelte';
</script>

<section class="px-3 nav:px-7" {@attach playOnView()}>
	<div class="relative min-h-205 overflow-hidden rounded-hero pb-79">
		<Backdrop
			height={820}
			hills={220}
			sunrise
			stars={[
				[118, 64, 5],
				[322, 38, 3.6],
				[246, 212, 4],
				[1012, 52, 4.4],
				[1226, 96, 3.4],
				[1300, 286, 5.6],
				[84, 388, 3.8],
				[1128, 224, 3]
			]}
			winds={[
				['M-40 196C200 160 380 240 640 196S1090 130 1430 180', 2],
				['M-40 340C240 306 470 384 740 334S1150 286 1430 326', 1.5],
				['M-40 112C180 92 430 138 680 106S1120 70 1430 98', 1.5],
				['M-40 462C210 440 440 494 700 458S1140 420 1430 452', 1.25]
			]}
		>
			<Cloud far class="top-24 left-37.5 w-62.5" />
			<Cloud far class="top-37.5 right-47.5 w-52.5" />
			<Cloud class="top-93 -left-37.5 w-160" />
			<Cloud class="top-84 -right-42.5 w-175 -scale-x-100" />
		</Backdrop>
		<div
			class="relative z-2 mx-auto flex max-w-272 flex-col items-center px-4 pt-19 text-center nav:px-6"
		>
			<h1 class="display max-w-260 text-[2.5rem]/[2.625rem] text-dawn nav:text-display">
				{SITE.tagline}
			</h1>
			<p class="rise mt-7 max-w-190 text-lead text-prose [--i:1] nav:text-hero">
				Boreas runs your app in a Docker container for each task, with a
				<span class="font-medium text-ink">stable link</span>
				that developers and testers can share.
			</p>
			<div class="rise mt-8 flex flex-wrap justify-center gap-3 [--i:2]">
				<a class="btn btn-xl btn-solid" href={docHref('getting-started')}>Get started</a>
				<a class="btn btn-xl btn-light" href={SITE.repo} rel="external noreferrer">
					View on GitHub
				</a>
			</div>
			<p class="rise mt-5 text-prose [--i:2]">Self-hosted · Starts with Docker Compose</p>
			<Marquee class="rise mt-9 [--i:3]" />
		</div>
	</div>
	<div class="rise relative z-3 mx-auto -mt-65 max-w-320 [--i:4]">
		<Directory />
	</div>
</section>
