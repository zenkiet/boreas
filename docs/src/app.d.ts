import type { ApiNavGroup, Heading } from '#shared/content';

declare global {
	namespace App {
		interface PageData {
			apiNav?: ApiNavGroup[];
			headings?: Heading[];
		}
	}

	interface ScrollIntoViewOptions {
		container?: 'all' | 'nearest';
	}

	interface RequestInit {
		targetAddressSpace?: 'local' | 'loopback';
	}
}

export {};
