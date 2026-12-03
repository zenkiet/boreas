<script lang="ts">
	import { resolve } from '$app/paths';
	import type { ClassValue } from 'svelte/elements';

	import { apiHref } from '#entities/api';
	import { SITE } from '#shared/content';
	import { Brand, docHref, PlayBadge } from '#shared/ui';

	let { class: className }: { class?: ClassValue } = $props();

	const PRODUCT = [
		{ id: 'features', label: 'Features' },
		{ id: 'how', label: 'How it works' },
		{ id: 'faq', label: 'Questions' }
	];

	const DOCS = [
		{ slug: 'getting-started', label: 'Get started' },
		{ slug: 'tasks', label: 'Work with tasks' },
		{ slug: 'deploy-from-ci', label: 'Deploy from your pipeline' },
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

	const TITLE = 'text-body font-semibold text-dawn';
	const LINK = 'mt-2.5 block text-label transition-colors duration-200 hover:text-accent-text';
</script>

<footer
	class={[
		'rounded-stage bg-white px-6 pt-8 pb-6 shadow-lift nav:px-12 nav:pt-12 nav:pb-7',
		className
	]}
>
	<div class="grid grid-cols-2 gap-8 sm:grid-cols-3 lg:grid-cols-5">
		<div class="col-span-full min-w-0 lg:col-span-2">
			<Brand />
			<p class="mt-3.5 max-w-75 text-callout">
				A separate test environment for every task, on a link the whole team can share.
			</p>
			<div class="mt-5 flex flex-wrap items-center gap-3">
				<PlayBadge height={40} />
				<span class="pill">App Store · Coming soon</span>
			</div>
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
		<div>
			<h3 class={TITLE}>Project</h3>
			{#each PROJECT as { href, label } (href)}
				<a class={LINK} {href} rel="external noreferrer">{label}</a>
			{/each}
		</div>
	</div>
	<div
		class="mt-10 flex flex-wrap justify-between gap-3 border-t border-sep pt-5.5 text-subhead text-label-2"
	>
		<span>© 2026 ZenSoftware</span>
		<span class="flex gap-5">
			{#each LEGAL as { slug, label } (slug)}
				<a
					class="inline-flex min-h-6 items-center transition-colors duration-200 hover:text-label"
					href={docHref(slug)}
				>
					{label}
				</a>
			{/each}
		</span>
	</div>
</footer>
