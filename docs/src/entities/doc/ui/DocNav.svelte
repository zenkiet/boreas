<script lang="ts">
	import { page } from '$app/state';
	import Bell from '@lucide/svelte/icons/bell';
	import BookOpen from '@lucide/svelte/icons/book-open';
	import Box from '@lucide/svelte/icons/box';
	import Code from '@lucide/svelte/icons/code';
	import File from '@lucide/svelte/icons/file-text';
	import Scale from '@lucide/svelte/icons/scale';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import Sliders from '@lucide/svelte/icons/sliders-horizontal';
	import Smartphone from '@lucide/svelte/icons/smartphone';
	import Sparkles from '@lucide/svelte/icons/sparkles';
	import Terminal from '@lucide/svelte/icons/terminal';
	import Users from '@lucide/svelte/icons/users';
	import Workflow from '@lucide/svelte/icons/workflow';
	import Zap from '@lucide/svelte/icons/zap';
	import type { Component } from 'svelte';

	import { docPath, type NavGroup } from '#shared/content';
	import { docHref } from '#shared/ui';

	let { nav, onpick }: { nav: NavGroup[]; onpick?: () => void } = $props();

	const ICON: Record<string, Component<{ size?: number; class?: string }>> = {
		'': BookOpen,
		'getting-started': Zap,
		tasks: Box,
		'projects-and-people': Users,
		notifications: Bell,
		bora: Sparkles,
		'deploy-from-ci': Workflow,
		api: Code,
		configuration: Sliders,
		development: Terminal,
		help: Smartphone,
		privacy: ShieldCheck,
		terms: Scale
	};
</script>

<nav aria-label="Pages" class="flex flex-col gap-5">
	{#each nav as group (group.title)}
		<section>
			<h2 class="mb-1 ps-2.5 pe-1 text-footnote font-semibold text-label">{group.title}</h2>
			<ul class="flex flex-col gap-px">
				{#each group.items as { slug, title } (slug)}
					{const Icon = $derived(ICON[slug] ?? File)}
					{const current = $derived(page.url.pathname === docPath(slug))}
					<li>
						<a
							href={docHref(slug)}
							aria-current={current ? 'page' : undefined}
							class={[
								'flex min-h-8.5 items-center gap-2.5 rounded-ctl py-1 ps-2.5 pe-1 text-subhead/5 pointer-coarse:min-h-11 transition-colors duration-150',
								current
									? 'bg-accent-soft font-semibold text-accent-text'
									: 'text-prose hover:bg-fill-2 hover:text-label'
							]}
							onclick={onpick}
						>
							<Icon size={16} class={current ? 'text-accent-text' : 'text-icon'} />
							{title}
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</nav>
