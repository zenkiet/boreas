import type { Attachment } from 'svelte/attachments';

import { reducedMotion } from '#shared/ui';

// Stagger items that arrive together. A later row on a small screen starts its own sequence.
export const reveal: Attachment<HTMLElement> = (group) => {
	if (reducedMotion()) return;
	const observer = new IntersectionObserver((entries) => {
		let index = 0;
		for (const { target, isIntersecting } of entries) {
			if (!isIntersecting || !(target instanceof HTMLElement)) continue;
			observer.unobserve(target);
			target.style.setProperty('--order', String(index++));
			target.dataset.reveal = 'shown';
		}
	});

	for (const item of group.querySelectorAll<HTMLElement>('[data-reveal]')) {
		item.dataset.reveal = 'pending';
		observer.observe(item);
	}

	return () => observer.disconnect();
};
