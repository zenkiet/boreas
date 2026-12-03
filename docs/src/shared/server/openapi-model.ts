import { parse } from 'yaml';

import type { Api, ApiOperation, ApiResponse, Json, Method } from '#shared/content';

import { reader, type Schema } from './openapi-schema.ts';

type Media = Record<string, { schema?: Schema }>;

interface Parameter {
	in: string;
	name: string;
	required?: boolean;
	schema?: Schema;
}

interface RawOperation {
	operationId: string;
	summary?: string;
	description?: string;
	security?: unknown[];
	parameters?: Parameter[];
	requestBody?: { content?: Media };
	responses: Record<string, { description?: string; content?: Media }>;
}

interface Document {
	info: { title: string; description?: string };
	paths: Record<string, Partial<Record<Lowercase<Method>, RawOperation>>>;
	components: {
		schemas: Record<string, Schema>;
		securitySchemes?: Record<string, { description?: string }>;
	};
}

const METHODS: Method[] = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];

const GROUPS = [
	{ title: 'Auth', under: ['/auth'] },
	{ title: 'Projects', under: ['/projects', '/metrics'] },
	{ title: 'Tasks', under: ['/projects/{project}/tasks'] },
	{
		title: 'Notifications',
		under: ['/notifications', '/projects/{project}/notifications', '/push']
	},
	{ title: 'Bora', under: ['/bora'] },
	{ title: 'Registry credentials', under: ['/registry-credentials'] },
	{ title: 'Users', under: ['/users'] },
	{ title: 'Public', under: ['/public'] },
	{ title: 'Health', under: ['/health', '/stats', '/events'] }
];

const FIRST = ['state', 'deploy', 'build'];

const shared = (paths: string[]) =>
	paths.reduce((parent, path) => {
		while (!path.startsWith(`${parent}/`)) parent = parent.slice(0, parent.lastIndexOf('/'));
		return parent;
	});

const place = (route: string) => {
	const [found] = GROUPS.flatMap(({ title, under }) =>
		under.map((prefix, at) => ({ title, prefix, at }))
	)
		.filter(({ prefix }) => route === prefix || route.startsWith(`${prefix}/`))
		.sort((a, b) => b.prefix.length - a.prefix.length);
	const [, segment = ''] = route.split('/');
	return found ?? { title: segment.charAt(0).toUpperCase() + segment.slice(1), at: 0 };
};

const rank = (at: number, route: string, method: Method) =>
	[
		at,
		route
			.split('/')
			.map((part) => (FIRST.includes(part) ? ` ${FIRST.indexOf(part)}` : part))
			.join('/'),
		METHODS.indexOf(method)
	].join('\t');

const first = (content: Media = {}) => Object.entries(content)[0] ?? [];

export const readApi = (text: string): Api => {
	const { info, paths, components } = parse(text) as Document;
	const { resolve, field, fields, returned, sample } = reader(components.schemas);
	const base = shared(Object.keys(paths));
	const known = new Map<string, Json>();
	for (const item of Object.values(paths))
		for (const { parameters = [] } of Object.values(item))
			for (const { name, schema } of parameters) {
				const { example } = resolve(schema);
				if (example !== undefined) known.set(name, example);
			}

	const asText = (json: Json) => (typeof json === 'string' ? json : JSON.stringify(json));
	const value = ({ name, schema }: Parameter) =>
		encodeURIComponent(asText(resolve(schema).example ?? known.get(name) ?? sample(schema)));

	const response = ([status, { description = '', content }]: [
		string,
		RawOperation['responses'][string]
	]): ApiResponse => {
		const [type, media] = first(content);
		const ok = status < '300';
		const json = type === 'application/json';
		return {
			status,
			description,
			type,
			...(json && ok ? returned(media.schema) : { fields: [] }),
			...(json && { example: ok ? sample(media.schema) : { error: description.toLowerCase() } })
		};
	};

	const operation = (path: string, method: Method, raw: RawOperation, group: string) => {
		const { parameters = [] } = raw;
		const among = (where: string) => parameters.filter((parameter) => parameter.in === where);
		const listed = (where: string) =>
			among(where).map(({ name, required = false, schema = {} }) =>
				field(name, schema, required, 0)
			);
		const query = among('query')
			.filter(({ required }) => required)
			.map((parameter) => `${parameter.name}=${value(parameter)}`);
		const [type, media] = first(raw.requestBody?.content);
		const json = type === 'application/json';
		return {
			slug: raw.operationId.toLowerCase(),
			group,
			method,
			path,
			summary: raw.summary ?? raw.operationId,
			description: raw.description ?? '',
			auth: !!raw.security?.length,
			pathParams: listed('path'),
			queryParams: listed('query'),
			...(type && {
				body: {
					type,
					fields: json ? fields(media.schema, 1) : [],
					...(json && { example: sample(media.schema) })
				}
			}),
			responses: Object.entries(raw.responses).map(response),
			sample:
				path.replace(/\{(\w+)\}/g, (whole, name) => {
					const parameter = among('path').find((candidate) => candidate.name === name);
					return parameter ? value(parameter) : whole;
				}) + (query.length ? `?${query.join('&')}` : '')
		} satisfies ApiOperation;
	};

	const placed = Object.entries(paths)
		.flatMap(([path, item]) => {
			const route = path.slice(base.length);
			const { title, at } = place(route);
			return METHODS.flatMap((method) => {
				const raw = item[method.toLowerCase() as Lowercase<Method>];
				return raw
					? [
							{
								title,
								rank: rank(at, route, method),
								operation: operation(path, method, raw, title)
							}
						]
					: [];
			});
		})
		.sort((a, b) => (a.rank < b.rank ? -1 : 1));

	return {
		title: info.title,
		description: info.description ?? '',
		base,
		security: Object.values(components.securitySchemes ?? {})[0]?.description ?? '',
		groups: [...new Set([...GROUPS, ...placed].map(({ title }) => title))]
			.map((title) => ({
				title,
				operations: placed.filter((entry) => entry.title === title).map((entry) => entry.operation)
			}))
			.filter(({ operations }) => operations.length > 0)
	};
};
