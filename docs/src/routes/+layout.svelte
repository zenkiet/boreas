<script lang="ts">
	import fraunces from '@fontsource-variable/fraunces/files/fraunces-latin-opsz-normal.woff2?url';
	import inter from '@fontsource-variable/inter/files/inter-latin-wght-normal.woff2?url';

	import '#app/styles/app.css';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="preload" href={inter} as="font" type="font/woff2" crossorigin="" />
	<link rel="preload" href={fraunces} as="font" type="font/woff2" crossorigin="" />
</svelte:head>

{@render children()}
