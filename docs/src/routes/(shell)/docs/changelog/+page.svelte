<script lang="ts">
	import { ChangelogPage } from '#pages/changelog';

	let { data } = $props();
</script>

<ChangelogPage releases={data.releases} headings={data.headings} />
