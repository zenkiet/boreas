import { resolve } from '$app/paths';
import MiniSearch from 'minisearch';

import type { Hit } from '#shared/content';

export type Found = Omit<Hit, 'text'>;

let index: Promise<MiniSearch<Hit>> | undefined;

// A setting such as BOREAS_LOG_LEVEL is found whole and by each of its words.
const tokenize = (text: string) =>
	text
		.split(/[^\p{L}\p{N}_]+/u)
		.flatMap((word) => (word.includes('_') ? [word, ...word.split('_')] : word))
		.filter(Boolean);

// Guides come before the API reference, and the legal texts last.
const weight = (crumb: string) => {
	if (crumb.startsWith('Guides › Legal')) return 0.7;
	return crumb.startsWith('Guides') ? 1.3 : 1;
};

const load = () =>
	(index ??= fetch(resolve('/search.json'))
		.then((response) => response.json())
		.then((hits: Hit[]) => {
			const built = new MiniSearch<Hit>({
				idField: 'href',
				fields: ['title', 'text'],
				storeFields: ['href', 'title', 'crumb', 'section'],
				tokenize,
				searchOptions: {
					boost: { title: 3 },
					prefix: true,
					fuzzy: 0.2,
					combineWith: 'AND',
					boostDocument: (_href, _term, stored) => weight((stored as Found).crumb)
				}
			});
			built.addAll(hits);
			return built;
		})
		.catch((error: unknown) => {
			index = undefined;
			throw error;
		}));

export const find = (query: string) =>
	load().then((built) => {
		const every = built.search(query);
		const some = every.length ? every : built.search(query, { combineWith: 'OR' });
		return some.slice(0, 8) as unknown as Found[];
	});

export const split = (text: string, query: string) => {
	const at = query ? text.toLowerCase().indexOf(query.toLowerCase()) : -1;
	return at < 0
		? [text, '', '']
		: [text.slice(0, at), text.slice(at, at + query.length), text.slice(at + query.length)];
};
