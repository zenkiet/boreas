import { docPath } from '#shared/content';
import { docs, markdown } from '#shared/server';

export const prerender = true;

export const GET = ({ url }: { url: URL }) =>
	new Response(
		docs
			.map(
				(doc) => `Source: ${url.origin}${docPath(doc.slug)}\n\n${markdown(doc, url.origin).trim()}`
			)
			.join('\n\n---\n\n'),
		{ headers: { 'content-type': 'text/plain; charset=utf-8' } }
	);
