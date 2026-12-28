<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';

	import { DocToc } from '#entities/doc';
	import { SITE, type Heading, type Release } from '#shared/content';
	import { Head } from '#shared/ui';

	let { releases, headings }: { releases: Release[]; headings: Heading[] } = $props();

	const LINK = 'transition-colors duration-150 hover:text-accent-text';
</script>

<Head title="Changelog · {SITE.name} docs" description="Every {SITE.name} release, newest first." />

<div class="guide-layout">
	<article class="max-w-180 min-w-0 flex-1 pb-14">
		<header class="mb-8 flex flex-wrap items-end justify-between gap-4">
			<div>
				<h1 class="doc-title">Changelog</h1>
				<p class="doc-lead">Every {SITE.name} release, newest first.</p>
			</div>
			<a class="arrow-link text-subhead" href="{SITE.repo}/releases" rel="external noreferrer">
				All releases on GitHub
				<ArrowUpRight size={14} />
			</a>
		</header>
		{#each releases as { version, date, day, groups }, at (version)}
			<section class="border-t border-sep py-5">
				<div class="flex items-center gap-3">
					<h2 id={version} tabindex="-1" class="text-headline text-label">
						<a class={LINK} href="{SITE.repo}/releases/tag/{version}" rel="external noreferrer">
							{version}
						</a>
					</h2>
					{#if at === 0}
						<span class="pill">Latest</span>
					{/if}
					<time class="ms-auto text-subhead text-label-2" datetime={date}>{day}</time>
				</div>
				{#each groups as { title, changes } (title)}
					<h3 class="mt-3 mb-1 text-subhead font-semibold text-label-2">{title}</h3>
					<ul class="flex flex-col gap-2">
						{#each changes as { scope, text, commit } (commit)}
							<li class="text-body/6.5 text-prose">
								{#if scope}
									<span
										class="me-1 rounded-chip bg-fill-3 px-1 py-0.5 font-mono text-footnote text-label-code"
									>
										{scope}
									</span>
								{/if}
								{text}
								<a
									class="ms-1 font-mono text-caption text-label-3 {LINK}"
									href="{SITE.repo}/commit/{commit}"
									rel="external noreferrer"
								>
									{commit}
								</a>
							</li>
						{/each}
					</ul>
				{/each}
			</section>
		{/each}
	</article>
	<aside class="guide-toc"><DocToc {headings} /></aside>
</div>
