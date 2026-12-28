import type { Attachment } from 'svelte/attachments';
import { on } from 'svelte/events';

// Where closedby="any" is not supported: close on a press and release both outside the dialog box.
// The pointer position decides, because the dialog is also the target of clicks on its own padding.
export const lightDismiss: Attachment<HTMLDialogElement> = (dialog) => {
	if ('closedBy' in HTMLDialogElement.prototype) return;
	const outside = ({ clientX: x, clientY: y }: PointerEvent) => {
		const box = dialog.getBoundingClientRect();
		return x < box.left || x > box.right || y < box.top || y > box.bottom;
	};
	let pressed = false;
	const offDown = on(dialog, 'pointerdown', (event) => (pressed = outside(event)));
	const offUp = on(dialog, 'pointerup', (event) => {
		if (pressed && outside(event)) dialog.close();
	});
	return () => (offDown(), offUp());
};
