<script lang="ts">
	import { SITE } from '#shared/content';
	import { Head } from '#shared/ui';
	import { SiteHeader } from '#widgets/site-header';

	import Apps from './Apps.svelte';
	import Bora from './Bora.svelte';
	import CardGrid from './CardGrid.svelte';
	import Closing from './Closing.svelte';
	import Deploy from './Deploy.svelte';
	import Faq from './Faq.svelte';
	import Hero from './Hero.svelte';
	import How from './How.svelte';
</script>

<Head
	title="{SITE.name}: a separate test environment for every task"
	description={SITE.description}
/>

<div class="relative flex min-h-dvh flex-col overflow-x-clip">
	<a
		href="#content"
		class="sr-only rounded-ctl bg-canvas px-3 py-2 text-subhead font-medium text-label shadow-over focus:not-sr-only focus:fixed focus:start-4 focus:top-4 focus:z-60"
	>
		Skip to main content
	</a>
	<SiteHeader />
	<main id="content">
		<Hero />
		<How />
		<Deploy />
		<Bora />
		<CardGrid />
		<Apps />
		<Faq />
	</main>
	<Closing />
</div>
