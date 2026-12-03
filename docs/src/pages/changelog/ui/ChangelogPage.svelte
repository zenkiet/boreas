<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';

	import { SITE, type Release } from '#shared/content';
	import { Head } from '#shared/ui';

	let { releases }: { releases: Release[] } = $props();

	const LINK = 'transition-colors duration-150 hover:text-accent-text';
</script>

<Head title="Changelog · {SITE.name} docs" description="Every {SITE.name} release, newest first." />

<div class="pt-10 nav:ps-11">
	<article class="max-w-180 pb-24">
		<header class="mb-8 flex flex-wrap items-end justify-between gap-4">
			<div>
				<h1 class="display text-[2.5rem]/11 max-sm:text-3xl/9">Changelog</h1>
				<p class="mt-2 text-headline font-normal text-label-2">
					Every {SITE.name} release, newest first.
				</p>
			</div>
			<a class="btn btn-sm btn-light" href="{SITE.repo}/releases" rel="external noreferrer">
				All releases on GitHub
				<ArrowUpRight size={14} />
			</a>
		</header>
		{#each releases as { version, date, day, groups }, at (version)}
			<section class="border-t border-sep py-8">
				<div class="flex items-center gap-3">
					<h2 id={version} class="text-headline text-label">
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
					<h3 class="mt-5 mb-2 text-subhead font-semibold text-label-2">{title}</h3>
					<ul class="flex flex-col gap-2">
						{#each changes as { scope, text, commit } (commit)}
							<li class="flex items-baseline gap-2 text-body/7 text-prose">
								{#if scope}
									<span class="pill">{scope}</span>
								{/if}
								<span class="min-w-0 flex-1">{text}</span>
								<a
									class="font-mono text-footnote text-label-3 {LINK}"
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
</div>
