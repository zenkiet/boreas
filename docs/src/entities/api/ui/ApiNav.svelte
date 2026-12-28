<script lang="ts">
	import { page } from '$app/state';
	import type { ResolvedPathname } from '$app/types';
	import BookOpen from '@lucide/svelte/icons/book-open';
	import type { Attachment } from 'svelte/attachments';

	import type { ApiNavGroup } from '#shared/content';

	import { apiHref } from '../model/href.ts';
	import MethodPill from './MethodPill.svelte';

	let { groups, onpick }: { groups: ApiNavGroup[]; onpick?: () => void } = $props();

	const ROW =
		'flex min-h-9 gap-2 rounded-ctl py-1.5 ps-2.5 pe-1 text-subhead/5.5 pointer-coarse:min-h-11 motion-safe:transition-colors motion-safe:duration-150';
	const ON = 'bg-accent-soft font-semibold text-accent-text';
	const OFF = 'text-prose hover:bg-fill-2 hover:text-label';

	const reveal: Attachment<HTMLElement> = (row) =>
		row.scrollIntoView({ block: 'nearest', container: 'nearest' });
</script>

{#snippet heading(title: string)}
	<h2 class="mb-1 ps-2.5 pe-1 text-footnote font-semibold text-label">{title}</h2>
{/snippet}

{#snippet overview(href: ResolvedPathname, title: string, Icon: typeof BookOpen, current: boolean)}
	<li>
		<a
			{href}
			aria-current={current ? 'page' : undefined}
			class={[ROW, 'items-center', current ? ON : OFF]}
			onclick={onpick}
		>
			<Icon size={16} class={current ? 'text-accent-text' : 'text-icon'} />
			{title}
		</a>
	</li>
{/snippet}

<nav aria-label="API reference" class="flex flex-col gap-5">
	<section>
		{@render heading('Overview')}
		<ul class="flex flex-col gap-px">
			{@render overview(apiHref(), 'Introduction', BookOpen, !page.params.operation)}
		</ul>
	</section>
	{#each groups as group (group.title)}
		<section>
			{@render heading(group.title)}
			<ul class="flex flex-col gap-px">
				{#each group.items as { slug, method, summary } (slug)}
					{const current = $derived(page.params.operation === slug)}
					<li>
						<a
							href={apiHref(slug)}
							aria-current={current ? 'page' : undefined}
							class={[ROW, 'items-start', current ? ON : OFF]}
							onclick={onpick}
							{@attach current && reveal}
						>
							<span class="flex h-6 w-11 flex-none items-center">
								<MethodPill {method} compact solid={current} />
							</span>
							{summary}
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</nav>
