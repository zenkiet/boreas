import type { Attachment } from 'svelte/attachments';
import { on } from 'svelte/events';

import { copyText } from '#shared/lib';

const timers = new WeakMap<Element, ReturnType<typeof setTimeout>>();

// The bubble beside the button is both the visible message and the live region.
const report = (button: HTMLElement, done: boolean) => {
	const tip = button.parentElement?.querySelector('[role="status"]');
	clearTimeout(timers.get(button));
	delete button.dataset.copied;
	delete button.dataset.failed;
	button.dataset[done ? 'copied' : 'failed'] = '';
	if (tip) tip.textContent = done ? 'Copied' : 'Copy failed';
	timers.set(
		button,
		setTimeout(() => {
			delete button.dataset.copied;
			delete button.dataset.failed;
			if (tip) tip.textContent = '';
		}, 2000)
	);
};

export const copyable: Attachment<HTMLElement> = (node) =>
	on(node, 'click', ({ target }) => {
		const button = target instanceof Element ? target.closest<HTMLElement>('.copy') : null;
		const pre = button?.closest('.code')?.querySelector('pre');
		const code = pre?.dataset.text ?? pre?.textContent;
		if (button && code) void copyText(code).then((done) => report(button, done));
	});
