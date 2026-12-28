import rehypeShiki from '@shikijs/rehype';
import type { Element, ElementContent, Properties, Root } from 'hast';
import { toString } from 'hast-util-to-string';
import rehypeSlug from 'rehype-slug';
import rehypeStringify from 'rehype-stringify';
import remarkGfm from 'remark-gfm';
import remarkParse from 'remark-parse';
import remarkRehype from 'remark-rehype';
import { unified } from 'unified';
import { SKIP, visit } from 'unist-util-visit';

import { SITE, docPath, slugOf, type Doc, type Heading, type Section } from '#shared/content';

type Outline = Pick<Doc, 'headings' | 'sections'>;

const ALERT = /^\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*/;

const LANGUAGE: Record<string, string> = {
	bash: 'Bash',
	sh: 'Shell',
	yaml: 'YAML',
	json: 'JSON',
	go: 'Go',
	ts: 'TypeScript',
	js: 'JavaScript',
	text: 'Text'
};

const LINK =
	'M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1';
const CLIP = 'M9 9h11v11H9zM5 15V6.5A2.5 2.5 0 0 1 7.5 4H15';
const CHECK = 'm5 12.5 4.5 4.5L19 7.5';
const INFO = 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM12 11v5M12 7.5v.5';

const el = (tagName: string, properties: Properties, children: ElementContent[] = []): Element => ({
	type: 'element',
	tagName,
	properties,
	children
});

const icon = (d: string, size: number, className?: string) =>
	el(
		'svg',
		{
			className: className ? [className] : undefined,
			viewBox: '0 0 24 24',
			width: size,
			height: size,
			fill: 'none',
			stroke: 'currentColor',
			strokeWidth: '1.75',
			strokeLinecap: 'round',
			strokeLinejoin: 'round',
			ariaHidden: 'true'
		},
		[el('path', { d })]
	);

export const route = (href: string) => {
	// The source is also read on GitHub. Keep reference links on the current docs host.
	const site = 'https://boreas.zenkiet.dev';
	if (href.startsWith(site + '/docs/')) return href.slice(site.length);
	if (/^(?:[a-z][a-z\d+.-]*:|#)/i.test(href)) return href;
	const [file, hash] = href.split('#');
	const anchor = hash ? `#${hash}` : '';
	if (file.startsWith('../'))
		return `${SITE.repo}/blob/main${new URL(file, 'file:///docs/content/').pathname}${anchor}`;
	return docPath(slugOf(file.replace(/\.md$/, ''))) + anchor;
};

const isHeading = (node: Element) => node.tagName === 'h2' || node.tagName === 'h3';

const outline = (tree: Root): Outline => {
	const headings: Heading[] = [];
	const sections: Section[] = [{ id: '', heading: '', text: '' }];
	for (const node of tree.children) {
		if (node.type === 'element' && isHeading(node)) {
			const id = String(node.properties.id);
			const text = toString(node);
			headings.push({ id, text, depth: node.tagName === 'h2' ? 2 : 3 });
			sections.push({ id, heading: text, text: '' });
		} else sections[sections.length - 1].text += `${toString(node).trim()}\n`;
	}
	return { headings, sections };
};

const figure = (pre: Element, region: (kind: string) => string) => {
	const code = pre.children.find(
		(child): child is Element => child.type === 'element' && child.tagName === 'code'
	);
	const language =
		[code?.properties.class, code?.properties.className]
			.flat()
			.map(String)
			.find((name) => name.startsWith('language-'))
			?.slice(9) ?? 'text';
	const name = LANGUAGE[language] ?? language;
	// Shiki makes the block focusable, since long lines scroll; a region name says what it holds.
	Object.assign(pre.properties, { role: 'region', ariaLabel: region(`${name} code`) });
	return el('figure', { className: ['code'] }, [
		el('div', { className: ['code-head'] }, [
			el('span', {}, [{ type: 'text', value: name }]),
			el('span', { className: ['copy-tip'], role: 'status' }, []),
			el('button', { type: 'button', className: ['copy'], ariaLabel: `Copy ${name} code` }, [
				icon(CLIP, 16, 'clip'),
				icon(CHECK, 16, 'check')
			])
		]),
		pre
	]);
};

const callout = (quote: Element) => {
	const first = quote.children.find(
		(child): child is Element => child.type === 'element' && child.tagName === 'p'
	);
	const lead = first?.children[0];
	const kind = lead?.type === 'text' ? ALERT.exec(lead.value)?.[1] : undefined;
	if (!kind || lead?.type !== 'text') return;
	lead.value = lead.value.replace(ALERT, '');
	return el('div', { className: ['callout', kind.toLowerCase()], role: 'note' }, [
		icon(INFO, 18),
		el('div', {}, [
			el('strong', {}, [{ type: 'text', value: kind[0] + kind.slice(1).toLowerCase() }]),
			...quote.children
		])
	]);
};

// Preserve the column names when a narrow layout shows one record per row.
const labelTable = (table: Element) => {
	const labels: string[] = [];
	visit(table, 'element', (row) => {
		if (row.tagName !== 'tr') return;
		const cells = row.children.filter((cell): cell is Element => cell.type === 'element');
		for (const [index, cell] of cells.entries()) {
			if (cell.tagName === 'th') labels.push(toString(cell));
			else if (index) cell.properties.dataLabel = labels[index];
		}
	});
	if (labels.length >= 3 || labels[0] === 'Stream') table.properties.className = ['stack'];
};

const docsTree = () => (tree: Root, file: { data: Record<string, unknown> }) => {
	Object.assign(file.data, outline(tree));
	visit(tree, 'element', (node) => {
		if (node.tagName === 'table') labelTable(node);
		// A soft break between path segments keeps long inline routes legible and copyable.
		if (node.tagName === 'code' && node.children.length === 1 && !node.properties.className) {
			const [text] = node.children;
			if (text.type === 'text' && text.value.includes('/')) {
				node.children = text.value
					.split(/(?<=[\w}])(?=\/)/)
					.flatMap((value, index): ElementContent[] => [
						...(index ? [el('wbr', {})] : []),
						{ type: 'text', value }
					]);
			}
		}
		if (node.tagName === 'th') node.properties.scope = 'col';
		if (node.tagName === 'a' && typeof node.properties.href === 'string') {
			node.properties.href = route(node.properties.href);
			if (/^https?:/.test(node.properties.href)) node.properties.rel = ['noreferrer'];
		}
		if (isHeading(node)) {
			// Focusable, so a link to the heading moves keyboard focus along with the scroll.
			node.properties.tabIndex = -1;
			node.children.push(
				el(
					'a',
					{
						className: ['anchor'],
						href: `#${node.properties.id}`,
						ariaLabel: `Link to ${toString(node)}`
					},
					[icon(LINK, 12)]
				)
			);
		}
	});
	// Scrollable tables and code blocks are regions; each needs a name unique on the page.
	let section = '';
	const seen = new Map<string, number>();
	const region = (kind: string) => {
		const key = `${section}\n${kind}`;
		const count = (seen.get(key) ?? 0) + 1;
		seen.set(key, count);
		return `${kind}${count > 1 ? ` ${count}` : ''} in ${section || 'the introduction'}`;
	};
	visit(tree, 'element', (node, index, parent) => {
		if (isHeading(node)) section = toString(node);
		if (!parent || index === undefined) return;
		const swap =
			node.tagName === 'pre'
				? figure(node, region)
				: node.tagName === 'blockquote'
					? callout(node)
					: node.tagName === 'table'
						? el(
								'div',
								{
									className: ['table-wrap'],
									role: 'region',
									tabIndex: 0,
									ariaLabel: region('Table')
								},
								[node]
							)
						: undefined;
		if (!swap) return;
		parent.children[index] = swap;
		return [SKIP, index + 1];
	});
};

const processor = unified()
	.use(remarkParse)
	.use(remarkGfm)
	.use(remarkRehype)
	.use(rehypeSlug)
	.use(rehypeShiki, {
		themes: { light: 'github-light-default', dark: 'github-dark-default' },
		defaultColor: false,
		addLanguageClass: true,
		defaultLanguage: 'text',
		fallbackLanguage: 'text',
		// Without langs, @shikijs/rehype first loads every bundled grammar (about 2 s).
		langs: [],
		lazy: true
	})
	.use(docsTree)
	.use(rehypeStringify);

const plain = (markdown: string) =>
	markdown
		.replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
		.replace(/[`*]/g, '')
		.replace(/\s+/g, ' ')
		.trim();

export const lead = (source: string) => {
	const [, title = '', rest = ''] = /^# (.+)\n+([\s\S]*)$/.exec(source) ?? [];
	const cut = rest.search(/\n\s*\n/);
	return {
		title,
		description: plain(cut < 0 ? rest : rest.slice(0, cut)),
		body: cut < 0 ? '' : rest.slice(cut)
	};
};

export const render = async (markdown: string) => {
	const file = await processor.process(markdown);
	return { html: String(file), ...(file.data as Outline) };
};
