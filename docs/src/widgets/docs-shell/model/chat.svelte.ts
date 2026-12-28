import type { Support } from '#shared/content';

interface Widget {
	toggle(): void;
	hide(): void;
	onShow(callback: () => void): void;
	onHide(callback: () => void): void;
}

declare global {
	interface Window {
		Libredesk?: Widget;
		LibredeskSettings?: Support & { hideLauncher: boolean };
	}
}

export const chat = $state({ open: false, ready: false });

const inject = (support: Support) =>
	document.body.append(
		Object.assign(document.createElement('script'), {
			src: `${support.baseURL}/widget.js`,
			fetchPriority: 'low',
			onload: () => {
				chat.ready = true;
				window.Libredesk?.onShow(() => (chat.open = true));
				window.Libredesk?.onHide(() => (chat.open = false));
			},
			// Clearing the settings lets the next docs page try again.
			onerror: () => (window.LibredeskSettings = undefined)
		})
	);

export const loadChat = (support: Support) => {
	if (window.LibredeskSettings) return;
	window.LibredeskSettings = { ...support, hideLauncher: true };
	if (document.readyState === 'complete') inject(support);
	else addEventListener('load', () => inject(support), { once: true });
};

export const toggleChat = () => window.Libredesk?.toggle();

export const hideChat = () => window.Libredesk?.hide();
