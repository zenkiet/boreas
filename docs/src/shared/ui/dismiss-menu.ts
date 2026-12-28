import type { Attachment } from 'svelte/attachments';
import { on } from 'svelte/events';

export const dismissMenu: Attachment<HTMLDetailsElement> = (details) => {
	const outside = ({ target }: Event) => {
		if (target instanceof Node && !details.contains(target)) details.open = false;
	};
	const offClick = on(document, 'click', outside);
	const offFocus = on(document, 'focusin', outside);
	const offKey = on(details, 'keydown', (event) => {
		if (event.key !== 'Escape' || !details.open) return;
		event.preventDefault();
		details.open = false;
		details.querySelector('summary')?.focus();
	});
	return () => {
		offClick();
		offFocus();
		offKey();
	};
};
