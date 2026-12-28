import { resolve } from '$app/paths';

import { LEGAL } from '#shared/content';

export const docHref = (slug: string) => {
	if (LEGAL.includes(slug)) return resolve('/(shell)/legal/[slug]', { slug });
	return slug ? resolve('/(shell)/docs/[[slug]]', { slug }) : resolve('/(shell)/docs/[[slug]]', {});
};
