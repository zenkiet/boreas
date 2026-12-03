<script lang="ts">
	import { MethodPill, apiHref } from '#entities/api';
	import { DocToc } from '#entities/doc';
	import { SITE, type Api, type ApiNavGroup, type Heading, type Table } from '#shared/content';
	import { docHref, Head } from '#shared/ui';

	import { CHIP } from './classes.ts';
	import CopyButton from './CopyButton.svelte';
	import GuideTable from './GuideTable.svelte';
	import Section from './Section.svelte';

	let {
		api,
		tokens,
		errors,
		groups
	}: {
		api: Pick<Api, 'title' | 'description' | 'base' | 'security'>;
		tokens: Table;
		errors: Table;
		groups: ApiNavGroup[];
	} = $props();

	const HEADINGS: Heading[] = [
		{ id: 'base-path', text: 'Base path', depth: 2 },
		{ id: 'authentication', text: 'Authentication', depth: 2 },
		{ id: 'errors', text: 'Errors', depth: 2 },
		{ id: 'resources', text: 'Resources', depth: 2 }
	];
	const TEXT = 'mb-3.5 text-body/7 text-prose';

	const count = $derived(groups.reduce((sum, group) => sum + group.items.length, 0));
</script>

<Head title="API reference · {SITE.name} docs" description={api.description} />

<div class="flex gap-12 pt-10 nav:ps-11">
	<article class="max-w-180 min-w-0 flex-1 pb-24">
		<header>
			<p class="text-subhead font-semibold text-accent-text">API reference</p>
			<h1 class="display mt-2.5 text-[2.5rem]/11 max-sm:text-3xl/9">{api.title}</h1>
			<p class="mt-2 text-headline font-normal text-label-2">{api.description}</p>
		</header>
		<Section id="base-path" title="Base path">
			<p class={TEXT}>
				Every path starts with <code class={CHIP}>{api.base}</code> on your own server, for example
				<code class={CHIP}>http://localhost:8080{api.base}/health</code>. This reference is
				generated from the server's OpenAPI contract: {count} operations in {groups.length} groups.
			</p>
			<div class="card flex min-h-13 items-center gap-2 ps-4 pe-2">
				<code class="min-w-0 flex-1 truncate font-mono text-subhead font-medium text-label-code">
					{api.base}
				</code>
				<CopyButton text={api.base} label="Copy base path" />
			</div>
		</Section>
		<Section id="authentication" title="Authentication">
			<p class={TEXT}>
				{api.security}. There are two token types, and both use their account's current permissions.
			</p>
			<GuideTable table={tokens} />
		</Section>
		<Section id="errors" title="Errors">
			<p class={TEXT}>
				Errors are JSON, for example <code class={CHIP}>{'{"error":"not found"}'}</code>.
			</p>
			<GuideTable table={errors} coded />
		</Section>
		<Section id="resources" title="Resources">
			<p class={TEXT}>
				Each operation has its own page with its fields, examples and a playground. The
				<a
					class="font-medium text-accent-text underline decoration-accent-line underline-offset-3 hover:decoration-accent-text"
					href={docHref('api')}
				>
					API guide
				</a> covers live streams and generating a client.
			</p>
			{#each groups as group (group.title)}
				<section class="card mt-4 p-1.5">
					<h3
						class="flex items-center justify-between px-2.5 pt-2.5 pb-1.5 text-body font-semibold text-label"
					>
						{group.title}
						<span class="pill">{group.items.length} operations</span>
					</h3>
					<ul class="gap-x-1.5 @[44rem]:columns-2">
						{#each group.items as { slug, method, summary } (slug)}
							<li class="break-inside-avoid">
								<a
									href={apiHref(slug)}
									class="menu-row min-h-9 items-start text-subhead/6 text-prose"
								>
									<span class="flex h-6 w-11 flex-none items-center">
										<MethodPill {method} compact />
									</span>
									{summary}
								</a>
							</li>
						{/each}
					</ul>
				</section>
			{/each}
		</Section>
	</article>
	<aside class="sticky top-38 hidden w-66 flex-none self-start @[56rem]:block">
		<DocToc headings={HEADINGS} />
	</aside>
</div>
