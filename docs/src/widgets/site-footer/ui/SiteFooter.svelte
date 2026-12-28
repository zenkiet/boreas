<script lang="ts">
	import { resolve } from '$app/paths';
	import ArrowUp from '@lucide/svelte/icons/arrow-up';

	import { apiHref } from '#entities/api';
	import { SITE } from '#shared/content';
	import { Brand, docHref, StoreBadges } from '#shared/ui';

	const PRODUCT = [
		{ id: 'features', label: 'Features' },
		{ id: 'how', label: 'How it works' },
		{ id: 'faq', label: 'Questions' }
	];

	const DOCS = [
		{ slug: 'getting-started', label: 'Get started' },
		{ slug: 'tasks', label: 'Tasks' },
		{ slug: 'deploy-from-ci', label: 'Deploy from CI' },
		{ slug: 'configuration', label: 'Configuration' }
	];

	const PROJECT = [
		{ href: SITE.repo, label: 'GitHub' },
		{ href: `${SITE.repo}/releases`, label: 'Releases' },
		{ href: `${SITE.repo}/blob/main/LICENSE`, label: 'License' }
	];

	const LEGAL = [
		{ slug: 'help', label: 'Help' },
		{ slug: 'privacy', label: 'Privacy' },
		{ slug: 'terms', label: 'Terms' }
	];

	const TITLE = 'mb-1 text-callout font-semibold text-dawn sm:text-body';
	const LINK =
		'flex min-h-11 items-center text-subhead text-label transition-colors duration-200 hover:text-accent-text sm:mt-2.5 sm:min-h-0 sm:text-body';
</script>

<footer class="wrap @container w-full py-6 sm:py-8 nav:py-11">
	<div
		class="grid grid-cols-[1fr_1fr_auto] gap-x-3 gap-y-6 sm:grid-cols-3 sm:gap-6 lg:grid-cols-5 @max-[17rem]:grid-cols-2"
	>
		<div class="col-span-full min-w-0 max-sm:border-b max-sm:border-sep max-sm:pb-5 lg:col-span-2">
			<div class="flex items-center justify-between">
				<Brand class="max-sm:min-h-11" />
				<a
					href="#content"
					aria-label="Back to top"
					class="group grid size-11 shrink-0 place-items-center rounded-full text-label-2 hover:text-label sm:hidden"
				>
					<span
						aria-hidden="true"
						class="grid size-9 place-items-center rounded-full group-hover:bg-fill-2 motion-safe:transition-[background-color,scale] motion-safe:group-active:scale-95"
					>
						<ArrowUp size={20} />
					</span>
				</a>
			</div>
			<p class="mt-3.5 hidden max-w-75 text-callout sm:block">
				A separate test environment for every task, on a link the whole team can share.
			</p>
			<div class="mt-3 sm:mt-5"><StoreBadges /></div>
		</div>
		<div>
			<h3 class={TITLE}>Product</h3>
			{#each PRODUCT as { id, label } (id)}
				<a class={LINK} href="#{id}">{label}</a>
			{/each}
			<a class={LINK} href={resolve('/(shell)/docs/changelog')}>Changelog</a>
		</div>
		<div>
			<h3 class={TITLE}>Docs</h3>
			{#each DOCS as { slug, label } (slug)}
				<a class={LINK} href={docHref(slug)}>{label}</a>
			{/each}
			<a class={LINK} href={apiHref()}>API reference</a>
		</div>
		<div
			class="@max-[17rem]:col-span-full @max-[17rem]:flex @max-[17rem]:flex-wrap @max-[17rem]:justify-between @max-[17rem]:gap-x-2"
		>
			<h3 class={[TITLE, 'w-full']}>Project</h3>
			{#each PROJECT as { href, label } (href)}
				<a class={LINK} {href} rel="external noreferrer">{label}</a>
			{/each}
		</div>
	</div>
	<div
		class="mt-5 flex flex-wrap items-center justify-between gap-x-3 border-t border-sep pt-3 text-footnote text-label-2 sm:mt-10 sm:pt-5.5 sm:text-subhead"
	>
		<span>© 2026 ZenSoftware</span>
		<span class="flex flex-wrap gap-x-3 sm:gap-x-5">
			{#each LEGAL as { slug, label } (slug)}
				<a
					class="inline-flex min-h-11 min-w-11 items-center transition-colors duration-200 hover:text-label sm:min-h-6 sm:min-w-0"
					href={docHref(slug)}
				>
					{label}
				</a>
			{/each}
		</span>
	</div>
</footer>
