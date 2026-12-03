import { resolve } from '$app/paths';

export const apiHref = (operation = '') =>
	operation
		? resolve('/(shell)/docs/api-reference/[[operation]]', { operation })
		: resolve('/(shell)/docs/api-reference/[[operation]]', {});
