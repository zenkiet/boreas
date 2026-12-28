import { resolve } from '$app/paths';

import { createSearch } from './search-index.ts';

export type { Found } from './search-index.ts';

let index: Promise<ReturnType<typeof createSearch>> | undefined;

const load = () =>
	(index ??= fetch(resolve('/search.json'))
		.then((response) => response.json())
		.then(createSearch)
		.catch((error: unknown) => {
			index = undefined;
			throw error;
		}));

export const find = (query: string) => load().then((search) => search(query));

export const split = (text: string, query: string) => {
	const at = query ? text.toLowerCase().indexOf(query.toLowerCase()) : -1;
	return at < 0
		? [text, '', '']
		: [text.slice(0, at), text.slice(at, at + query.length), text.slice(at + query.length)];
};
