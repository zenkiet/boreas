<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import Terminal from '@lucide/svelte/icons/terminal';
	import type { ClassValue } from 'svelte/elements';

	import { SITE } from '#shared/content';
	import { copyable, timeline } from '#shared/ui';

	import { cut, lengthOf, type Token } from '../model/typing.ts';

	let { playing = false, class: className }: { playing?: boolean; class?: ClassValue } = $props();

	const COMMAND = 'font-semibold text-label';
	const KEYWORD = 'text-(--code-keyword)';
	const NAME = 'text-(--code-variable)';
	const VALUE = 'text-(--code-string)';
	const CODE: Token[] = [
		['git', COMMAND],
		[` clone ${SITE.repo}.git `],
		['&&', KEYWORD],
		[' '],
		['cd', COMMAND],
		[' boreas\n'],
		['cat', COMMAND],
		[' > .env '],
		["<<'EOF'", KEYWORD],
		['\n'],
		['BOREAS_ADMIN_PASSWORD', NAME],
		['='],
		['change-me', VALUE],
		['\n'],
		['POSTGRES_PASSWORD', NAME],
		['='],
		['change-me-too', VALUE],
		['\nEOF\n'],
		['docker', COMMAND],
		[' compose up --build -d']
	];
	const TEXT = CODE.map(([text]) => text).join('');

	let typed = $state(lengthOf(CODE));

	$effect(() => {
		if (!playing) return;
		return timeline(async (wait) => {
			typed = 0;
			await wait(700);
			while (typed < TEXT.length) {
				typed++;
				await wait(TEXT[typed - 1] === '\n' ? 240 : 14);
			}
		});
	});
</script>

<div
	class={[
		'code w-full max-w-170 overflow-hidden rounded-card bg-white text-start shadow-edge',
		className
	]}
	{@attach copyable}
>
	<div
		class="flex min-h-11 items-center gap-2 border-b border-sep ps-4 pe-2 text-footnote/none font-medium text-label-2"
	>
		<Terminal size={16} />
		Quick start
		<span class="ms-auto text-caption font-normal text-label-2" role="status"></span>
		<button
			type="button"
			class="copy group icon-btn data-copied:text-ready data-failed:text-blocked"
			aria-label="Copy the quick start commands"
		>
			<Copy size={16} class="group-data-copied:hidden" />
			<Check size={16} class="hidden group-data-copied:block" />
		</button>
	</div>
	<pre
		class="grid px-5 py-4 font-mono text-[0.84375rem]/[1.375rem] whitespace-pre-wrap text-label-code"
		data-text={TEXT}><span class="invisible [grid-area:1/1]" aria-hidden="true">{TEXT}</span><span
			class="[grid-area:1/1]"
			>{#each cut(CODE, typed) as [text, tone], at (at)}<span class={tone}>{text}</span
				>{/each}{#if typed < TEXT.length}<span class="caret"></span>{/if}</span
		></pre>
</div>
