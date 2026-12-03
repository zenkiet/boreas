import { error } from '@sveltejs/kit';

import { LEGAL } from '#shared/content';
import { docPage, docs } from '#shared/server';

export const entries = () =>
	docs.filter(({ slug }) => !LEGAL.includes(slug)).map(({ slug }) => ({ slug }));

export const load = ({ url }: { url: URL }) =>
	docPage(url) ?? error(404, 'This page does not exist');
