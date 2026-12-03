import type { ApiNavGroup } from '#shared/content';

declare global {
	namespace App {
		interface PageData {
			apiNav?: ApiNavGroup[];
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
