<script lang="ts">
	import { playOnView, Sky } from '#shared/ui';

	import Downloads from './Downloads.svelte';
	import SectionHead from './SectionHead.svelte';
	import StatusBar from './StatusBar.svelte';
</script>

<section class="pt-20">
	<div class="wrap">
		<SectionHead compact title="A team app on the web, iOS and Android.">
			<p>
				Run and watch every environment from the team app or through the API. The team app is a
				separate project; the server ships the public directory.
			</p>
		</SectionHead>
		<div class="@container mt-8">
			<div class="stage h-110" {@attach playOnView()}>
				<Sky soft hills={false} time="evening" />
				<div
					class="absolute top-13 left-4 w-185 overflow-hidden rounded-t-card bg-white shadow-lift @min-[66rem]:left-[calc(50%-31.125rem)]"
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
					class="absolute top-10 right-4 w-44 rounded-[2.5rem] bg-ink p-2 shadow-[0_24px_48px_-20px_rgb(11_18_32/0.5)] @min-[40rem]:w-59 @min-[66rem]:right-auto @min-[66rem]:left-[calc(50%+13.875rem)]"
				>
					<!-- #f2f2f7 is the screenshot's own background, so the status bar runs into it. -->
					<div class="@container overflow-hidden rounded-stage bg-[#f2f2f7]">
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
		<Downloads />
	</div>
</section>
