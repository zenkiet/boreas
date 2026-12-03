import { error } from '@sveltejs/kit';

import {
	api,
	apiErrors,
	apiTokens,
	aroundOperation,
	findOperation,
	operations
} from '#shared/server';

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
		tokens: apiTokens,
		errors: apiErrors,
		operation,
		...(operation && aroundOperation(operation.slug))
	};
};
