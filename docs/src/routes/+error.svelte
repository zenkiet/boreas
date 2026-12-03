<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	import { SITE } from '#shared/content';
	import { Brand, docHref } from '#shared/ui';

	const missing = $derived(page.status === 404);
</script>

<svelte:head>
	<title>{missing ? 'Page not found' : 'Something went wrong'} · {SITE.name}</title>
</svelte:head>

<main class="grid min-h-dvh place-items-center px-5 py-16 text-center">
	<div>
		<Brand class="justify-center" />
		<p class="display mt-10 text-title1 text-dawn">{page.status}</p>
		<h1 class="mt-3 text-lead text-label-2">
			{missing ? 'This page does not exist.' : page.error?.message}
		</h1>
		<div class="mt-8 flex flex-wrap justify-center gap-3">
			<a class="btn btn-lg btn-solid" href={resolve('/')}>Go home</a>
			<a class="btn btn-lg btn-light" href={docHref('')}>Read the docs</a>
		</div>
	</div>
</main>
