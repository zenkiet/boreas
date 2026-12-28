import { GROUPS, INDEX, docPath, markdownPath, slugOf } from '#shared/content';
import type { Doc, Hit, NavGroup } from '#shared/content';

import { releases } from './changelog.ts';
import { lead, render, route } from './markdown.ts';
import { apiHits } from './openapi.ts';

const sources = import.meta.glob<string>('../../../content/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
});

const build = async (file: string, group: string): Promise<Doc> => {
	const source = sources[`../../../content/${file}.md`];
	if (!source) throw new Error(`content/${file}.md is listed in GROUPS but does not exist`);
	const { title, description, body } = lead(source);
	if (!title) throw new Error(`content/${file}.md must start with a "# Title" line`);
	return {
		slug: slugOf(file),
		title: file === INDEX ? 'Introduction' : title,
		description,
		group,
		source,
		...(await render(body))
	};
};

export const docs = await Promise.all(
	GROUPS.flatMap(({ title, files }) => files.map((file) => build(file, title)))
);

export const nav: NavGroup[] = GROUPS.map(({ title }) => ({
	title,
	items: docs.filter((doc) => doc.group === title).map(({ slug, title }) => ({ slug, title }))
}));

const around = (slug: string) => {
	const at = docs.findIndex((doc) => doc.slug === slug);
	const link = (doc?: Doc) => doc && { slug: doc.slug, title: doc.title };
	return { previous: link(docs[at - 1]), next: link(docs[at + 1]) };
};

// Relative links only resolve on GitHub; the copies the site serves point at the site.
export const markdown = ({ source }: Doc, origin: string) =>
	source.replace(/\]\(([^)\s]+)\)/g, (_, href: string) => {
		const to = route(href);
		return `](${to.startsWith('/') ? origin + to : to})`;
	});

export const docPage = ({ pathname, origin }: URL) => {
	const doc = docs.find(({ slug }) => docPath(slug) === pathname);
	return (
		doc && {
			slug: doc.slug,
			title: doc.title,
			description: doc.description,
			group: doc.group,
			html: doc.html,
			headings: doc.headings,
			markdown: markdown(doc, origin),
			...around(doc.slug)
		}
	);
};

export const docMarkdown = ({ pathname, origin }: URL) => {
	const doc = docs.find(({ slug }) => markdownPath(slug) === pathname);
	return (
		doc &&
		new Response(markdown(doc, origin), {
			headers: { 'content-type': 'text/markdown; charset=utf-8' }
		})
	);
};

export const hits: Hit[] = [
	...docs.flatMap((doc) => [
		{
			href: docPath(doc.slug),
			title: doc.title,
			crumb: `Guides › ${doc.group}`,
			text: `${doc.description}\n${doc.sections[0].text}`,
			section: false
		},
		...doc.sections.slice(1).map((section) => ({
			href: `${docPath(doc.slug)}#${section.id}`,
			title: section.heading,
			crumb: `Guides › ${doc.group} › ${doc.title}`,
			text: section.text,
			section: true
		}))
	]),
	{
		href: '/docs/changelog',
		title: 'Changelog',
		crumb: 'Docs',
		text: 'Every release of Boreas, newest first: versions, new features and bug fixes.',
		section: false
	},
	...releases.map(({ version, day, groups }) => ({
		href: `/docs/changelog#${version}`,
		title: version,
		crumb: `Changelog › ${day}`,
		text: groups
			.flatMap(({ title, changes }) =>
				changes.map(({ scope, text, commit }) =>
					[title, scope, text, commit].filter(Boolean).join(' · ')
				)
			)
			.join('\n'),
		section: true
	})),
	...apiHits
];
