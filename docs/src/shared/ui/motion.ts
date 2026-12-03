import type { Attachment } from 'svelte/attachments';

export const reducedMotion = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

export const playOnView =
	(onchange?: (on: boolean) => void): Attachment<HTMLElement> =>
	(node) => {
		const observer = new IntersectionObserver(
			([entry]) => {
				node.dataset.play = entry.isIntersecting ? 'on' : 'off';
				onchange?.(entry.isIntersecting);
			},
			{ threshold: 0.25 }
		);
		observer.observe(node);
		return () => observer.disconnect();
	};

// One wait at a time: stopping clears the pending one, so the script never resumes.
export const timeline = (script: (wait: (ms: number) => Promise<void>) => Promise<void>) => {
	let timer: ReturnType<typeof setTimeout> | undefined;
	if (!reducedMotion())
		void script((ms) => new Promise((resolve) => (timer = setTimeout(resolve, ms))));
	return () => clearTimeout(timer);
};
