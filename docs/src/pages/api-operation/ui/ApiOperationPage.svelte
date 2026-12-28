<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import GitPullRequestArrow from '@lucide/svelte/icons/git-pull-request-arrow';
	import { MediaQuery } from 'svelte/reactivity';

	import { SITE, type ApiNavItem, type ApiOperation, type Table } from '#shared/content';
	import { Head } from '#shared/ui';

	import { opening } from '../model/text.ts';
	import Inline from './Inline.svelte';
	import OperationPager from './OperationPager.svelte';
	import OperationSections from './OperationSections.svelte';
	import RequestBar from './RequestBar.svelte';
	import RequestExample from './RequestExample.svelte';
	import ResponseExample from './ResponseExample.svelte';

	let {
		operation,
		security,
		errors,
		previous,
		next
	}: {
		operation: ApiOperation;
		security: string;
		errors: Table;
		previous?: ApiNavItem;
		next?: ApiNavItem;
	} = $props();

	const wide = new MediaQuery('(min-width: 74rem)');
	const text = $derived(opening(operation.description));
</script>

<Head
	title="{operation.summary} · {SITE.name} API"
	description={text.lead.replaceAll('`', '') || `${operation.method} ${operation.path}`}
/>

<div
	class="grid grid-cols-1 gap-x-10 pt-5 nav:ps-10.5 nav:pt-7 @[56rem]:grid-cols-[minmax(0,1fr)_23rem] @[64rem]:grid-cols-[minmax(0,1fr)_27rem]"
>
	<header class="max-w-180 min-w-0">
		<p class="text-subhead font-semibold text-accent-text">{operation.group}</p>
		<h1 class="doc-title">{operation.summary}</h1>
		{#if text.lead}
			<p class="doc-lead"><Inline text={text.lead} /></p>
		{/if}
		{#key operation.slug}<RequestBar {operation} />{/key}
	</header>
	<aside
		aria-label="Examples"
		class="min-w-0 pt-5 @[56rem]:sticky @[56rem]:top-[calc(var(--bar)+1.75rem)] @[56rem]:col-start-2 @[56rem]:row-span-2 @[56rem]:row-start-1 @[56rem]:max-h-[calc(100dvh-var(--bar)-3rem)] @[56rem]:self-start @[56rem]:overflow-auto @[56rem]:p-0.5"
	>
		<RequestExample {operation} />
		{#key operation.slug}
			<details class="group mt-1" open={wide.current}>
				<summary
					class="flex min-h-11 cursor-pointer list-none items-center gap-2 text-subhead font-medium text-prose hover:text-label [&::-webkit-details-marker]:hidden"
				>
					<ChevronRight size={15} class="group-open:rotate-90 motion-safe:transition-transform" />
					Response examples
					<span class="ms-auto text-footnote font-normal text-label-2">
						{operation.responses.length} {operation.responses.length === 1 ? 'code' : 'codes'}
					</span>
				</summary>
				<ResponseExample responses={operation.responses} />
			</details>
		{/key}
	</aside>
	<article class="max-w-180 min-w-0">
		{#each text.rest as paragraph, at (at)}
			<p class="mt-4 text-body/7 text-prose"><Inline text={paragraph} /></p>
		{/each}
		{#key operation.slug}<OperationSections {operation} {security} {errors} />{/key}
	</article>
	<footer class="mt-12 flex max-w-180 min-w-0 flex-col gap-6 pb-24">
		<a
			class="btn btn-sm btn-light self-start"
			href="{SITE.repo}/issues/new?title={encodeURIComponent(`API: ${operation.summary}`)}"
			rel="external noreferrer"
		>
			<GitPullRequestArrow size={14} />
			Raise issue
		</a>
		<OperationPager {previous} {next} />
		<p class="flex justify-end border-t border-sep pt-6 text-subhead text-label-3">
			<span class="flex gap-5">
				<a class="hover:text-label" href={SITE.repo} rel="external noreferrer">GitHub</a>
				<a class="hover:text-label" href="{SITE.repo}/releases" rel="external noreferrer">
					Releases
				</a>
			</span>
		</p>
	</footer>
</div>
