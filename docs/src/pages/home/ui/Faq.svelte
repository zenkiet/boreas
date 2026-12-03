<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Plus from '@lucide/svelte/icons/plus';

	import { docHref } from '#shared/ui';

	import { FAQ } from '../model/faq.ts';
	import Inline from './Inline.svelte';
</script>

<section id="faq" class="pt-20" aria-labelledby="faq-title">
	<div class="wrap max-w-208">
		<h2 id="faq-title" class="reveal display relative text-3xl nav:text-title2">
			Before you install.
		</h2>
		<div class="mt-8 grid gap-3">
			{#each FAQ as { question, answer, more }, at (question)}
				<details class="faq-item group card" open={at === 0}>
					<summary
						class="flex min-h-16 cursor-pointer list-none items-center justify-between gap-4 rounded-card px-6 py-4.5 text-headline text-label [&::-webkit-details-marker]:hidden"
					>
						{question}
						<Plus
							size={20}
							class="text-label-2 group-open:rotate-45 motion-safe:transition-[rotate] motion-safe:duration-450 motion-safe:ease-spring"
						/>
					</summary>
					<div class="max-w-160 px-6 pb-5.5">
						<p><Inline text={answer} /></p>
						{#if more}
							<a class="arrow-link mt-3" href="{docHref(more.slug)}#{more.hash}">
								{more.text}
								<ArrowRight size={16} />
							</a>
						{/if}
					</div>
				</details>
			{/each}
		</div>
	</div>
</section>
