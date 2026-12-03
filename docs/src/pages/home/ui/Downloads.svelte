<script lang="ts">
	import { asset } from '$app/paths';

	import { PlayBadge } from '#shared/ui';

	// Apple's mark from Simple Icons (CC0), on a 24 by 24 grid.
	const APPLE =
		'M12.152 6.896c-.948 0-2.415-1.078-3.96-1.04-2.04.027-3.91 1.183-4.961 3.014-2.117 3.675-.546 9.103 1.519 12.09 1.013 1.454 2.208 3.09 3.792 3.039 1.52-.065 2.09-.987 3.935-.987 1.831 0 2.35.987 3.96.948 1.637-.026 2.676-1.48 3.676-2.948 1.156-1.688 1.636-3.325 1.662-3.415-.039-.013-3.182-1.221-3.22-4.857-.026-3.04 2.48-4.494 2.597-4.559-1.429-2.09-3.623-2.324-4.39-2.376-2-.156-3.675 1.09-4.61 1.09zM15.53 3.83c.843-1.012 1.4-2.427 1.245-3.83-1.207.052-2.662.805-3.532 1.818-.78.896-1.454 2.338-1.273 3.714 1.338.104 2.715-.688 3.559-1.701';
</script>

<article
	class="tint-scope relative mt-4 overflow-hidden rounded-stage bg-white shadow-lift"
	aria-labelledby="get-the-app"
>
	<div class="sky-tint afternoon"></div>
	<div
		class="relative flex flex-col items-center gap-x-10 gap-y-5 px-6 py-7 text-center nav:flex-row nav:justify-between nav:px-8 nav:py-6 nav:text-left"
	>
		<div class="flex flex-col items-center gap-x-4 gap-y-3 nav:flex-row">
			<img src={asset('favicon.svg')} alt="" width="56" height="56" class="size-14 flex-none" />
			<div>
				<h3 id="get-the-app" class="display text-title3 text-dawn">Get the Boreas app</h3>
				<p class="text-subhead text-prose">For Android 8.0 and iOS 18.6 or later.</p>
			</div>
		</div>
		<div class="flex flex-wrap items-center justify-center gap-3">
			<PlayBadge />
			<span
				class="inline-flex min-h-13 items-center gap-2.5 rounded-[0.7rem] bg-ink/8 pr-4.5 pl-3.5 text-prose"
			>
				<svg class="size-7 flex-none" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
					<path d={APPLE} />
				</svg>
				<span class="grid text-left leading-none">
					<span class="text-[0.6875rem] font-medium">Coming soon on the</span>
					<span class="mt-1 text-[1.1875rem] font-semibold tracking-[-0.01em]">App Store</span>
				</span>
			</span>
		</div>
	</div>
</article>
