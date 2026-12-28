<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Plus from '@lucide/svelte/icons/plus';

	import { docHref } from '#shared/ui';

	import { FAQ } from '../model/faq.ts';
	import Inline from './Inline.svelte';
</script>

<section id="faq" class="mt-11 nav:mt-16" aria-labelledby="faq-title">
	<div class="wrap max-w-208">
		<h2 id="faq-title" class="display text-3xl sm:text-title2">Before you install</h2>
		<div class="mt-5 divide-y divide-line border-y border-line">
			{#each FAQ as { question, answer, more }, at (question)}
				<details class="disclosure group" open={at === 0}>
					<summary
						class="flex min-h-14 cursor-pointer list-none items-center justify-between gap-4 py-3 text-body font-semibold text-label [&::-webkit-details-marker]:hidden"
					>
						{question}
						<Plus
							size={20}
							class="text-label-2 group-open:rotate-45 motion-safe:transition-transform motion-safe:duration-200 motion-safe:ease-out"
						/>
					</summary>
					<div class="max-w-160 pb-5">
						<p><Inline text={answer} /></p>
						{#if more}
							<a class="arrow-link mt-1 sm:mt-3" href="{docHref(more.slug)}#{more.hash}">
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
