import { SITE, markdownPath } from '#shared/content';
import { docs } from '#shared/server';

export const prerender = true;

export const GET = ({ url }: { url: URL }) =>
	new Response(
		[
			`# ${SITE.name}`,
			`> ${SITE.description}`,
			'## Docs',
			docs
				.map(
					({ slug, title, description }) =>
						`- [${title}](${url.origin}${markdownPath(slug)}): ${description}`
				)
				.join('\n')
		].join('\n\n'),
		{ headers: { 'content-type': 'text/plain; charset=utf-8' } }
	);
