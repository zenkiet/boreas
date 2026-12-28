import MiniSearch from 'minisearch';

import type { Hit } from '#shared/content';

export type Found = Omit<Hit, 'text'> & { snippet?: string };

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

const preview = (hit: Hit, query: string): Found => {
	const { href, title, section, crumb, text } = hit;
	const endpoint = crumb.startsWith('API reference');
	const release = crumb.startsWith('Changelog');
	const at = text.toLowerCase().indexOf(query);
	let snippet = '';
	if (endpoint) snippet = text.split('\n', 1)[0];
	else if (at >= 0 && !title.toLowerCase().includes(query)) {
		const line = text.lastIndexOf('\n', at) + 1;
		const start = at - line > 35 ? text.indexOf(' ', at - 35) + 1 : line;
		const end = text.indexOf('\n\n', at);
		const excerpt = text
			.slice(start > 0 && start <= at ? start : line, end < 0 ? undefined : end)
			.replace(/\s+/g, ' ')
			.trim();
		snippet = excerpt.length > 120 ? excerpt.slice(0, 120).replace(/\s+\S*$/, '') + '…' : excerpt;
	} else if (release) snippet = text.split('\n', 1)[0];
	return { href, title, section, crumb, snippet };
};

export const createSearch = (hits: Hit[]) => {
	const built = new MiniSearch<Hit>({
		idField: 'href',
		fields: ['title', 'text'],
		storeFields: ['crumb'],
		tokenize,
		searchOptions: {
			boost: { title: 3 },
			prefix: true,
			fuzzy: 0.2,
			combineWith: 'AND',
			boostDocument: (_href, _term, stored) => weight(String(stored?.crumb))
		}
	});
	built.addAll(hits);
	const byHref = new Map(hits.map((hit) => [hit.href, hit]));
	return (input: string) => {
		const query = input.toLowerCase().trim();
		// Splitting a version at dots would also match unrelated numbers in examples.
		if (/^v?\d+\.\d+\.\d+$/.test(query)) {
			const version = query.replace(/^v?/, 'v');
			const release = byHref.get('/docs/changelog#' + version);
			return release ? [preview(release, query)] : [];
		}
		const path = /^(?:(get|post|put|patch|delete) )?(\/\S+)/.exec(query);
		if (query.startsWith('boreas_') || path) {
			// The API guide omits the common /api/v1 prefix.
			const full = path && !path[2].startsWith('/api/') ? query.replace('/', '/api/v1/') : query;
			const direct = hits.filter(({ text }) => {
				const lower = text.toLowerCase();
				return lower.includes(query) || lower.includes(full);
			});
			const rank = (hit: Hit) => {
				if (hit.crumb.startsWith('API reference')) {
					const endpoint = hit.text.split('\n', 1)[0].toLowerCase();
					return endpoint === full || endpoint.endsWith(' ' + full) ? 3 : 2;
				}
				if (!hit.href.startsWith('/docs/configuration#')) return 0;
				return hit.text.toLowerCase().split('\n').includes(query) ? 2 : 1;
			};
			direct.sort((a, b) => rank(b) - rank(a));
			return direct.slice(0, 8).map((hit) => preview(hit, query));
		}
		const every = built.search(query);
		const results = every.length ? every : built.search(query, { combineWith: 'OR' });
		return results.slice(0, 8).map(({ id }) => preview(byHref.get(String(id))!, query));
	};
};
