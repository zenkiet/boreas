<script lang="ts">
	import { SITE } from '#shared/content';

	import badge from './google-play-badge.png';

	let { height = 52 }: { height?: number } = $props();
</script>

<a
	class="inline-block rounded-[0.7rem] motion-safe:transition-transform motion-safe:duration-200 motion-safe:hover:-translate-y-0.5"
	href={SITE.play}
	rel="external noreferrer"
>
	<img src={badge} alt="Get it on Google Play" width={Math.round((height * 564) / 168)} {height} />
</a>
