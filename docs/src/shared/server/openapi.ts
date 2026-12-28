import { apiPath, type ApiNavGroup, type ApiOperation, type Hit } from '#shared/content';

import raw from '../../../../api/openapi.yaml?raw';
import { readApi } from './openapi-model.ts';

export const api = readApi(raw);

export const operations = api.groups.flatMap((group) => group.operations);

const link = ({ slug, method, path, summary }: ApiOperation) => ({ slug, method, path, summary });

export const apiNav: ApiNavGroup[] = api.groups.map((group) => ({
	title: group.title,
	items: group.operations.map(link)
}));

export const findOperation = (slug: string) =>
	operations.find((operation) => operation.slug === slug);

export const aroundOperation = (slug: string) => {
	const at = operations.findIndex((operation) => operation.slug === slug);
	const [previous, next] = [operations[at - 1], operations[at + 1]];
	return { previous: previous && link(previous), next: next && link(next) };
};

export const apiHits: Hit[] = [
	{
		href: apiPath(''),
		title: 'API reference',
		crumb: 'Docs',
		text: api.description,
		section: false
	},
	...operations.map((operation) => ({
		href: apiPath(operation.slug),
		title: operation.summary,
		crumb: `API reference › ${operation.group}`,
		text: [
			`${operation.method} ${operation.path}`,
			operation.description,
			[...operation.pathParams, ...operation.queryParams, ...(operation.body?.fields ?? [])]
				.map((field) => field.name)
				.join(', ')
		].join('\n'),
		section: false
	}))
];
