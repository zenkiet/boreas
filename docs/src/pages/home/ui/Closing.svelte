<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';

	import { docHref } from '#shared/ui';
	import { SiteFooter } from '#widgets/site-footer';

	import QuickStart from './QuickStart.svelte';
</script>

<div class="mt-11 bg-surface-2 nav:mt-16">
	<section class="wrap grid items-center gap-6 py-9 nav:grid-cols-2 nav:gap-15 nav:py-12">
		<div>
			<h2 class="display text-3xl sm:text-title2">Run your first task</h2>
			<p class="mt-3 max-w-120 text-body/6.5 text-prose">
				Clone Boreas, set your passwords and start the server with Docker Compose. Try it with the
				public nginx image.
			</p>
			<a class="arrow-link mt-1 text-callout sm:mt-4" href={docHref('getting-started')}>
				Open the setup guide <ArrowRight size={16} />
			</a>
		</div>
		<QuickStart />
	</section>
</div>
<SiteFooter />
