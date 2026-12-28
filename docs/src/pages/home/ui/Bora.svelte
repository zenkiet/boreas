<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { docHref, Mascot, reducedMotion } from '#shared/ui';

	import { reveal } from './reveal.ts';

	let look = $state<[number, number]>([0, 0]);
	let mascot: HTMLElement;

	const follow = (event: PointerEvent) => {
		if (event.pointerType !== 'mouse' || reducedMotion()) return;
		const box = mascot.getBoundingClientRect();
		const dx = event.clientX - (box.left + box.width / 2);
		const dy = event.clientY - (box.top + box.height / 2);
		const length = Math.max(160, Math.hypot(dx, dy));
		look = [dx / length, dy / length];
	};
</script>

<section class="wrap mt-11 nav:mt-16">
	<div class="grid items-center gap-6 nav:grid-cols-2 nav:gap-15">
		<div class="relative sm:pe-20">
			<h2
				class="display text-3xl max-sm:flex max-sm:min-h-16 max-sm:items-center max-sm:pe-16 sm:text-title2"
			>
				Ask Bora about a failed task
			</h2>
			<p class="mt-3 text-body/6.5 text-prose">
				Bora checks recent logs, builds and metrics. Connect Sourcebot to ask about code too. Only
				you can see the conversation. You approve each proposed change.
			</p>
			<a class="arrow-link mt-1 text-callout sm:mt-4" href={docHref('bora')}>
				How Bora works <ArrowRight size={16} />
			</a>
			<div
				role="presentation"
				bind:this={mascot}
				class="absolute -end-2 top-0 size-18 sm:-end-3 sm:top-6 sm:size-27"
				onpointermove={follow}
				onpointerleave={() => (look = [0, 0])}
			>
				<Mascot {look} class="size-full" />
			</div>
		</div>
		<figure class="rounded-row bg-surface-2 p-5">
			<figcaption class="text-callout font-medium text-label">
				Why does pay-91 keep failing?
			</figcaption>
			<blockquote
				{@attach reveal}
				class="mt-4 border-s-2 border-accent-line ps-4 text-callout/6 text-prose"
			>
				<p class="mb-1 font-semibold text-accent-text">Bora</p>
				<p data-reveal>
					The app is running, but its database is stopped. The logs show
					<code>connection refused</code> on <code>payments-db:5432</code>.
				</p>
				<p data-reveal class="mt-2">Start <code>payments-db</code>, then retry the request.</p>
			</blockquote>
		</figure>
	</div>
</section>
