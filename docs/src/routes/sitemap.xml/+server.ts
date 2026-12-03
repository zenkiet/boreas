import { apiPath, docPath } from '#shared/content';
import { docs, operations } from '#shared/server';

export const prerender = true;

export const GET = ({ url }: { url: URL }) =>
	new Response(
		`<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${[
			'/',
			...docs.map(({ slug }) => docPath(slug)),
			'/docs/changelog',
			apiPath(''),
			...operations.map(({ slug }) => apiPath(slug))
		]
			.map((path) => `\t<url><loc>${url.origin}${path}</loc></url>`)
			.join('\n')}\n</urlset>\n`,
		{ headers: { 'content-type': 'application/xml; charset=utf-8' } }
	);
