<script lang="ts">
	import GitPullRequestArrow from '@lucide/svelte/icons/git-pull-request-arrow';
	import Pencil from '@lucide/svelte/icons/pencil';

	import { DocPager, DocToc } from '#entities/doc';
	import { INDEX, SITE, type Heading, type NavItem } from '#shared/content';
	import { copyable, Head } from '#shared/ui';

	import CopyPage from './CopyPage.svelte';

	let {
		slug,
		title,
		description,
		group,
		html,
		headings,
		markdown,
		previous,
		next
	}: {
		slug: string;
		title: string;
		description: string;
		group: string;
		html: string;
		headings: Heading[];
		markdown: string;
		previous?: NavItem;
		next?: NavItem;
	} = $props();

	const file = $derived(`docs/content/${slug || INDEX}.md`);
	// The legal texts open with their date, which says nothing in a search result.
	const summary = $derived(
		description.startsWith('Last updated') ? `${title} for the ${SITE.name} team app.` : description
	);
</script>

<Head title="{title} · {SITE.name} docs" description={summary} />

<div class="guide-layout">
	<article class="max-w-180 min-w-0 flex-1">
		<header class="mb-6">
			<div class="flex items-center justify-between gap-4">
				<p class="text-subhead font-semibold text-accent-text">{group}</p>
				<CopyPage {slug} {markdown} />
			</div>
			<h1 class="doc-title">{title}</h1>
			<p class="doc-lead">{description}</p>
		</header>
		<div class="prose" {@attach copyable}>
			{@html html}
		</div>
		<footer class="mt-10 flex flex-col gap-6 pb-14">
			<div class="flex flex-wrap items-center gap-3 text-subhead">
				<a
					class="btn btn-sm btn-light"
					href="{SITE.repo}/edit/main/{file}"
					rel="external noreferrer"
				>
					<Pencil size={14} />
					Suggest edits
				</a>
				<a
					class="btn btn-sm btn-light"
					href="{SITE.repo}/issues/new?title={encodeURIComponent(`Docs: ${title}`)}"
					rel="external noreferrer"
				>
					<GitPullRequestArrow size={14} />
					Raise issue
				</a>
			</div>
			<DocPager {previous} {next} />
			<p class="flex justify-end border-t border-sep pt-6 text-subhead text-label-3">
				<a class="hover:text-label" href={SITE.repo} rel="external noreferrer">GitHub</a>
			</p>
		</footer>
	</article>
	<aside class="guide-toc">
		<DocToc {headings} />
	</aside>
</div>
