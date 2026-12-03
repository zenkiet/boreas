<script lang="ts">
	import GitPullRequestArrow from '@lucide/svelte/icons/git-pull-request-arrow';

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

	const text = $derived(opening(operation.description));
</script>

<Head
	title="{operation.summary} · {SITE.name} API"
	description={text.lead.replaceAll('`', '') || `${operation.method} ${operation.path}`}
/>

<div
	class="grid grid-cols-1 gap-x-12 pt-10 nav:ps-11 @[56rem]:grid-cols-[minmax(0,1fr)_24rem] @[64rem]:grid-cols-[minmax(0,1fr)_28rem]"
>
	<article class="max-w-180 min-w-0">
		<header>
			<p class="text-subhead font-semibold text-accent-text">{operation.group}</p>
			<h1 class="display mt-2.5 text-[2.5rem]/11 max-sm:text-3xl/9">{operation.summary}</h1>
			{#if text.lead}
				<p class="mt-2 text-headline font-normal text-label-2"><Inline text={text.lead} /></p>
			{/if}
		</header>
		{#key operation.slug}<RequestBar {operation} />{/key}
		{#each text.rest as paragraph, at (at)}
			<p class="mt-5 text-body/7 text-prose first-of-type:mt-6"><Inline text={paragraph} /></p>
		{/each}
		<OperationSections {operation} {security} {errors} />
	</article>
	<aside
		aria-label="Examples"
		class="flex min-w-0 flex-col gap-6 pt-11 @[56rem]:sticky @[56rem]:top-38 @[56rem]:row-span-2 @[56rem]:max-h-[calc(100dvh-11rem)] @[56rem]:self-start @[56rem]:pt-0"
	>
		<RequestExample {operation} />
		{#key operation.slug}<ResponseExample responses={operation.responses} />{/key}
	</aside>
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
