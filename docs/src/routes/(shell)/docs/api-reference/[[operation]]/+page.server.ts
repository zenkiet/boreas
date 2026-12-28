import { error } from '@sveltejs/kit';

import type { ApiOperation, Heading } from '#shared/content';
import {
	api,
	apiErrors,
	apiTokens,
	aroundOperation,
	deployCommand,
	findOperation,
	operations
} from '#shared/server';

const HEADINGS: Heading[] = [
	{ id: 'base-path', text: 'Base path', depth: 2 },
	{ id: 'authentication', text: 'Authentication', depth: 2 },
	{ id: 'errors', text: 'Errors', depth: 2 },
	{ id: 'resources', text: 'Resources', depth: 2 }
];

const operationHeadings = (operation: ApiOperation): Heading[] => {
	const headings: Heading[] = [];
	const add = (id: string, text: string) => headings.push({ id, text, depth: 2 });
	if (operation.auth) add('authorizations', 'Authorizations');
	if (operation.pathParams.length) add('path-parameters', 'Path parameters');
	if (operation.queryParams.length) add('query-parameters', 'Query parameters');
	if (operation.body) add('body', 'Body');
	if (operation.responses.some(({ status }) => status < '300')) add('response', 'Response');
	if (operation.responses.some(({ status }) => status >= '400')) add('errors', 'Errors');
	return headings;
};

export const entries = () => [
	{ operation: '' },
	...operations.map(({ slug }) => ({ operation: slug }))
];

export const load = ({ params }: { params: { operation?: string } }) => {
	const operation = params.operation ? findOperation(params.operation) : undefined;
	if (params.operation && !operation) error(404, 'This operation does not exist');
	return {
		api: {
			title: api.title,
			description: api.description,
			base: api.base,
			security: api.security
		},
		headings: operation ? operationHeadings(operation) : HEADINGS,
		tokens: apiTokens,
		errors: apiErrors,
		operation:
			operation?.slug === 'post-projects-project-tasks-name-deploy'
				? { ...operation, deployCommand }
				: operation,
		...(operation && aroundOperation(operation.slug))
	};
};
