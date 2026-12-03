<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';

	import { SITE } from '#shared/content';
	import { Brand, docHref } from '#shared/ui';

	import NavLinks from './NavLinks.svelte';

	const ENTER = 220;
	const LEAVE = 160;

	let shown = $state(false);

	const follow: Attachment = () => {
		const sync = () => {
			if (window.scrollY > ENTER) shown = true;
			else if (window.scrollY < LEAVE) shown = false;
		};
		sync();
		return on(window, 'scroll', sync, { passive: true });
	};
</script>

<div class="sticky top-4 z-50 h-0 px-3 nav:px-8" {@attach follow}>
	<nav
		aria-label="Main, floating"
		class={[
			'mx-auto flex min-h-17 max-w-304 items-center justify-between gap-4 rounded-card bg-white/90 ps-6 pe-4 shadow-island backdrop-blur-xl motion-safe:transition-[opacity,translate,visibility] motion-safe:duration-300 motion-safe:ease-out',
			!shown && 'invisible -translate-y-[110%] opacity-0'
		]}
	>
		<Brand />
		<div class="hidden items-center gap-0.5 nav:flex">
			<NavLinks />
		</div>
		<div class="flex items-center gap-2">
			<a
				class="nav-link text-subhead/none text-prose max-sm:hidden"
				href={SITE.repo}
				rel="external noreferrer"
			>
				GitHub
			</a>
			<a class="btn btn-sm btn-solid" href={docHref('getting-started')}>Get started</a>
		</div>
	</nav>
</div>
