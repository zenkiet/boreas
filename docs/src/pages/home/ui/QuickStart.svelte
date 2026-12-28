<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
	import SkipForward from '@lucide/svelte/icons/skip-forward';
	import Terminal from '@lucide/svelte/icons/terminal';
	import type { Attachment } from 'svelte/attachments';
	import { on } from 'svelte/events';
	import { MediaQuery } from 'svelte/reactivity';

	import { SITE } from '#shared/content';
	import { copyable } from '#shared/ui';

	const commands = [`git clone ${SITE.repo}.git`, 'cd boreas', 'touch .env', 'chmod 600 .env'];
	const motion = new MediaQuery(
		'(prefers-reduced-motion: no-preference) and (forced-colors: none)'
	);
	let line = $state(commands.length);
	const typing = $derived(line < commands.length);
	const label = $derived(typing ? 'Show all commands' : 'Replay typing');

	const finish = () => {
		line = commands.length;
	};
	const replay = () => {
		line = 0;
	};

	const autoplay: Attachment<HTMLElement> = (node) => {
		if (!motion.current) return;
		line = -1;
		const observer = new IntersectionObserver(([entry]) => {
			if (!entry.isIntersecting) return;
			observer.disconnect();
			if (line < 0) replay();
		});
		observer.observe(node);
		// Finish before a drag selects any text.
		const off = on(node, 'pointerdown', finish);
		return () => {
			off();
			observer.disconnect();
			finish();
		};
	};
</script>

<div
	class="code @container min-w-0 overflow-hidden rounded-row bg-canvas shadow-edge"
	{@attach copyable}
>
	<div
		class="flex min-h-11 items-center gap-2 border-b border-sep ps-4 pe-2 text-footnote/none font-medium text-label-2"
	>
		<Terminal size={16} class="text-accent-text" />
		<span class="me-auto">Prepare the project</span>
		<span class="text-caption font-normal text-label-2 @max-[20rem]:sr-only" role="status"></span>
		{#if motion.current}
			<button
				type="button"
				class="icon-btn"
				aria-label={label}
				title={label}
				onclick={typing ? finish : replay}
			>
				{#if typing}<SkipForward size={16} />{:else}<RotateCcw size={16} />{/if}
			</button>
		{/if}
		<button
			type="button"
			class="copy group icon-btn data-copied:text-ready data-failed:text-blocked"
			aria-label="Copy setup commands"
			onclick={finish}
		>
			<Copy size={16} class="group-data-copied:hidden" />
			<Check size={16} class="hidden group-data-copied:block" />
		</button>
	</div>
	<!-- Keep the entire command in the document while typing, including when the URL wraps. -->
	<pre
		{@attach autoplay}
		class="relative py-3.5 ps-[calc(1rem+2ch)] pe-4 font-mono text-footnote/6 break-all whitespace-break-spaces text-label-code"
	>{#each commands as command, index (command)}{index ? '\n' : ''}<span
				class={['command', { active: index === line, waiting: index > line }]}
				style:--length={command.length}
				onanimationend={() => {
					if (index === line) line++;
				}}>{command}</span>{/each}</pre>
</div>

<style>
	.command::before {
		position: absolute;
		inset-inline-start: 1rem;
		content: '$' / '';
		color: var(--app-accent-text);
		font-weight: 600;
	}

	@media screen and (prefers-reduced-motion: no-preference) and (forced-colors: none) {
		.waiting {
			opacity: 0;
		}

		/* Two backgrounds reveal the ink and move the cursor over the same wrapped text. */
		.active {
			--end: calc(var(--length) * 1ch);
			color: transparent;
			background:
				linear-gradient(var(--app-label-code) 0 0) 0 center / var(--end) 100% no-repeat,
				linear-gradient(var(--app-accent-text) 0 0) var(--end) center / 0.85ch 1.2em no-repeat;
			background-clip: text, border-box;
			animation: type calc(var(--length) * 28ms) steps(var(--length)) 160ms backwards;
		}
	}

	@keyframes type {
		from {
			background-size:
				0 100%,
				0.85ch 1.2em;
			background-position:
				0 center,
				0 center;
		}
	}
</style>
