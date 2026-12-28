<script lang="ts">
	import { resolve } from '$app/paths';

	import { apiHref } from '#entities/api';

	import DocsMenu from './DocsMenu.svelte';
</script>

<a class="nav-link" href="#how">How it works</a>
<a class="nav-link" href="#features">Features</a>
<DocsMenu />
<a class="nav-link" href={apiHref()}>API reference</a>
<a class="nav-link" href={resolve('/(shell)/docs/changelog')}>Changelog</a>
