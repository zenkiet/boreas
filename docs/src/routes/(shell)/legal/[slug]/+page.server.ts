import { error } from '@sveltejs/kit';

import { LEGAL } from '#shared/content';
import { docPage } from '#shared/server';

export const entries = () => LEGAL.map((slug) => ({ slug }));

export const load = ({ url }: { url: URL }) =>
	docPage(url) ?? error(404, 'This page does not exist');
