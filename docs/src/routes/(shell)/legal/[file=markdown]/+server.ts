import { error } from '@sveltejs/kit';

import { LEGAL } from '#shared/content';
import { docMarkdown } from '#shared/server';

export const prerender = true;

export const entries = () => LEGAL.map((slug) => ({ file: `${slug}.md` }));

export const GET = ({ url }: { url: URL }) =>
	docMarkdown(url) ?? error(404, 'This page does not exist');
