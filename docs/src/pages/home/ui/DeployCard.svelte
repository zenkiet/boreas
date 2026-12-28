<script lang="ts">
	import { StatusGlyph } from '#shared/ui';

	import { reveal } from './reveal.ts';
</script>

<figure class="overflow-hidden rounded-row border border-line">
	<figcaption
		class="flex flex-wrap items-center gap-2 bg-surface-2 px-4 py-3 text-callout font-semibold text-label sm:px-5"
	>
		Faster product search
		<span class="ms-auto font-mono text-footnote font-normal text-label-2">web-523</span>
	</figcaption>
	<dl
		{@attach reveal}
		class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-3 px-4 py-4 text-subhead sm:px-5"
	>
		<dt>App URL</dt>
		<dd data-reveal class="font-mono wrap-anywhere text-accent-text">/storefront/web-523/</dd>
		<dt>Image</dt>
		<dd data-reveal class="font-mono text-label">sha256:84688c…</dd>
		<dt>Container</dt>
		<dd data-reveal class="flex items-center gap-2 font-medium text-ready">
			<StatusGlyph kind="deployed" size={16} /> Running
		</dd>
		<dt>Dev status</dt>
		<dd data-reveal class="flex items-center gap-2 font-medium text-progress-text">
			<StatusGlyph kind="progress" size={16} /> In progress
		</dd>
	</dl>
</figure>
