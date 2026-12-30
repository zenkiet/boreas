<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';

	import { SITE } from '#shared/content';
	import { Brand, docHref, ThemeSwitch } from '#shared/ui';

	import NavLinks from './NavLinks.svelte';
</script>

<header class="@container sticky top-0 z-40 bg-canvas/95 backdrop-blur-md">
	<div
		class="flex h-(--bar) items-center justify-between gap-2 ps-4 pe-3 @[55rem]:grid @[55rem]:grid-cols-[1fr_auto_1fr] @[55rem]:px-11"
	>
		<Brand
			class="min-h-11 justify-self-start @max-[21rem]:gap-1.5 @max-[21rem]:text-lg @max-[20rem]:[&_span]:hidden"
		/>
		<nav aria-label="Main" class="hidden items-center @[55rem]:flex">
			<NavLinks />
		</nav>
		<div
			class="flex items-center gap-0.5 justify-self-end text-subhead font-medium text-label @[22.5rem]:gap-1.5 @[40rem]:gap-3"
		>
			<a class="grid min-h-11 min-w-11 place-items-center @[55rem]:hidden" href={docHref('')}>
				Docs
			</a>
			<a
				class="hidden min-h-11 items-center gap-1 hover:text-accent-text @[72rem]:inline-flex"
				href={SITE.repo}
				rel="external noreferrer"
			>
				GitHub <ArrowUpRight size={15} />
			</a>
			<ThemeSwitch />
			<a
				class="inline-flex min-h-11 items-center rounded-full"
				href={SITE.webApp}
				target="_blank"
				rel="external noreferrer"
			>
				<span
					class="btn btn-sm btn-solid gap-1.5 pe-3.5 font-[550] @max-[40rem]:min-h-8.5 @max-[40rem]:ps-3.5 @[22.5rem]:@max-[40rem]:pe-3"
				>
					Open app <ArrowUpRight size={15} class="@max-[22.5rem]:hidden" />
				</span>
			</a>
		</div>
	</div>
</header>
