<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { docHref, StoreBadges } from '#shared/ui';

	import { reveal } from './reveal.ts';
	import StatusBar from './StatusBar.svelte';
</script>

<section class="wrap mt-11 nav:mt-16">
	<div class="flex flex-wrap items-end justify-between gap-4">
		<div>
			<h2 class="display text-3xl sm:text-title2">The team app</h2>
			<p class="mt-2 max-w-140 text-body/6.5 text-prose">
				Manage tasks, inspect logs and check resource usage on Android, iPhone or the web.
			</p>
			<a class="arrow-link mt-1 text-callout sm:mt-4" href={docHref('help')}>
				Connect to your server <ArrowRight size={16} />
			</a>
		</div>
		<StoreBadges />
	</div>
	<div class="@container mt-6">
		<div
			{@attach reveal}
			class="relative h-88 overflow-hidden rounded-card bg-accent-soft [--rise:1.5rem] @min-[40rem]:h-108"
		>
			<div
				data-reveal
				class="absolute top-10 left-4 hidden w-185 overflow-hidden rounded-t-card bg-canvas shadow-lift @min-[40rem]:block @min-[66rem]:left-[calc(50%-31.125rem)]"
			>
				<div class="flex h-9 items-center gap-1.5 border-b border-sep px-3.5">
					{#each [0, 1, 2] as dot (dot)}
						<span class="size-2.5 rounded-full bg-line"></span>
					{/each}
					<span class="mx-auto font-mono text-caption text-label-3">boreas.example.com</span>
				</div>
				<enhanced:img
					src="../assets/app-home.png"
					alt="The team app's Home screen: a live chart of CPU, memory and network above the list of projects"
					width="1480"
					loading="lazy"
					class="block w-full"
				/>
			</div>
			<div
				data-reveal
				class="absolute top-5 left-1/2 w-56 -translate-x-1/2 rounded-[2.5rem] bg-ink p-2 shadow-[0_24px_48px_-20px_rgb(11_18_32/0.5)] @min-[40rem]:top-10 @min-[40rem]:right-4 @min-[40rem]:left-auto @min-[40rem]:w-59 @min-[40rem]:translate-x-0 @min-[66rem]:right-auto @min-[66rem]:left-[calc(50%+13.875rem)]"
			>
				<!-- #f2f2f7 is the screenshot's own background, so the status bar runs into it. -->
				<div class="@container overflow-hidden rounded-[2rem] bg-[#f2f2f7]">
					<StatusBar />
					<enhanced:img
						src="../assets/app-phone.png"
						alt="The team app on a phone: projects with their blocked, in progress and ready counts"
						width="440"
						loading="lazy"
						class="block w-full"
					/>
				</div>
			</div>
		</div>
	</div>
</section>
