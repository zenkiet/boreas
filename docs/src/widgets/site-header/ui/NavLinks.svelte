<script lang="ts">
	import { resolve } from '$app/paths';

	import { docHref } from '#shared/ui';

	import DocsMenu from './DocsMenu.svelte';

	let { menu = false }: { menu?: boolean } = $props();

	const SECTIONS = [
		{ id: 'features', label: 'Features' },
		{ id: 'how', label: 'How it works' }
	];
</script>

{#each SECTIONS as { id, label } (id)}
	<a class="nav-link" href="#{id}">{label}</a>
{/each}
{#if menu}
	<DocsMenu />
{:else}
	<a class="nav-link" href={docHref('')}>Docs</a>
{/if}
<a class="nav-link" href={docHref('api')}>API</a>
<a class="nav-link" href={resolve('/(shell)/docs/changelog')}>Changelog</a>
