<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';

	import { SITE } from '#shared/content';
	import { Brand, docHref } from '#shared/ui';

	import Island from './Island.svelte';
	import NavLinks from './NavLinks.svelte';
</script>

<Island />
<header
	class="rise relative z-40 grid min-h-18 grid-cols-[1fr_auto_1fr] items-center px-4 nav:px-12"
>
	<Brand class="justify-self-start" />
	<nav aria-label="Main" class="hidden items-center gap-0.5 nav:flex">
		<NavLinks menu />
	</nav>
	<div class="col-start-3 flex items-center gap-2 justify-self-end">
		<a
			class="nav-link text-subhead/none text-prose max-sm:hidden"
			href={SITE.repo}
			rel="external noreferrer"
		>
			GitHub
			<ArrowUpRight size={14} />
		</a>
		<a class="btn btn-sm btn-solid" href={docHref('getting-started')}>Get started</a>
	</div>
</header>
