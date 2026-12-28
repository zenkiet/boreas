<script lang="ts">
	import { SITE } from '#shared/content';

	import appStore from './app-store-badge.svg';
	import googlePlay from './google-play-badge.svg';
</script>

<div class="flex flex-wrap items-center gap-2.5 min-[22rem]:gap-3">
	<a href={SITE.appStore} rel="external noreferrer">
		<img src={appStore} alt="Download on the App Store" width="132" height="44" />
	</a>
	<a href={SITE.play} rel="external noreferrer">
		<img src={googlePlay} alt="Get it on Google Play" width="148" height="44" />
	</a>
</div>

<style>
	a {
		display: grid;
		min-height: 44px;
		align-items: center;
		border-radius: var(--radius-ctl);
	}

	img {
		width: auto;
		height: 44px;
	}

	@media (width < 22rem) {
		img {
			height: 40px;
		}
	}
</style>
