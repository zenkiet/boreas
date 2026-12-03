<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import { playOnView } from '#shared/ui';

	import AccessArt from './AccessArt.svelte';
	import ActivityArt from './ActivityArt.svelte';
	import BuildArt from './BuildArt.svelte';
	import LinksArt from './LinksArt.svelte';
	import LockArt from './LockArt.svelte';
	import StatusArt from './StatusArt.svelte';

	const CARDS = [
		{
			title: 'Separate task links',
			text: "Test several changes without replacing each other's builds.",
			span: 'nav:col-span-12',
			art: LinksArt
		},
		{
			title: 'Build visibility',
			text: 'See the deployed commit, pipeline progress, logs and live resource use.',
			span: 'nav:col-span-12',
			art: BuildArt
		},
		{
			title: 'Testing status',
			text: 'Mark work as in progress, blocked or ready.',
			span: 'nav:col-span-9',
			art: StatusArt
		},
		{
			title: 'Team access',
			text: 'Project roles and single-task grants decide who can manage what.',
			span: 'nav:col-span-15',
			art: AccessArt
		},
		{
			title: 'Notifications',
			text: 'Follow activity in the app, in team chat or by push.',
			span: 'nav:col-span-15',
			art: ActivityArt
		},
		{
			title: 'Preview options',
			text: 'Lock a link with a password, or frame a mobile web app.',
			span: 'nav:col-span-9',
			art: LockArt
		}
	];

	let plays = $state(CARDS.map(() => 0));

	const moment =
		(at: number): Attachment<HTMLElement> =>
		(node) => {
			let seen = false;
			const view = playOnView((visible) => {
				if (!visible || seen || matchMedia('(hover: hover)').matches) return;
				seen = true;
				plays[at]++;
			})(node);
			const hover = on(node, 'pointerenter', (event) => {
				if (event.pointerType === 'mouse') plays[at]++;
			});
			return () => {
				view?.();
				hover();
			};
		};
</script>

<section class="pt-20">
	<div class="wrap">
		<h2 class="reveal display relative max-w-155 text-3xl nav:text-title2">
			What every task comes with.
		</h2>
		<div class="mt-8 grid gap-5 nav:grid-cols-24">
			{#each CARDS as { title, text, span, art: Art }, at (title)}
				<article class={['card flex h-90 flex-col overflow-hidden', span]} {@attach moment(at)}>
					<header class="px-6 pt-5.5 pb-4.5">
						<h3 class="text-lead font-medium text-label">{title}</h3>
						<p class="mt-0.5 text-callout">{text}</p>
					</header>
					<div
						class="tint-scope relative flex-1 overflow-hidden border-t border-sep"
						aria-hidden="true"
					>
						<div class="sky sky-soft"></div>
						<div class="sky-tint afternoon"></div>
						<Art play={plays[at]} />
					</div>
				</article>
			{/each}
		</div>
	</div>
</section>
