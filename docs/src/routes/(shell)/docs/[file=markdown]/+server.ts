import { error } from '@sveltejs/kit';

import { LEGAL } from '#shared/content';
import { docMarkdown, docs } from '#shared/server';

export const prerender = true;

export const entries = () =>
	docs
		.filter(({ slug }) => !LEGAL.includes(slug))
		.map(({ slug }) => ({ file: `${slug || 'index'}.md` }));

export const GET = ({ url }: { url: URL }) =>
	docMarkdown(url) ?? error(404, 'This page does not exist');
