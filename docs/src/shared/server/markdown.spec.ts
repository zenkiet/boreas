import assert from 'node:assert/strict';
import { test } from 'node:test';

import { lead, render, route } from './markdown.ts';

test('lead splits the title and the first paragraph from the body', () => {
	const { title, description, body } = lead('# Tasks\n\nRun [one](a.md) `image`.\n\n## Next\n');
	assert.equal(title, 'Tasks');
	assert.equal(description, 'Run one image.');
	assert.match(body, /## Next/);
});

test('render rewrites links, outlines headings and frames code', async () => {
	const { html, headings, sections } = await render(
		'See [tasks](tasks.md#lock) and [the licence](../../LICENSE).\n\n## Lock a task\n\n```bash\ncurl -f\n```\n'
	);
	assert.match(html, /href="\/docs\/tasks#lock"/);
	assert.match(html, /blob\/main\/LICENSE/);
	assert.match(html, /<figure class="code">/);
	assert.deepEqual(headings, [{ id: 'lock-a-task', text: 'Lock a task', depth: 2 }]);
	assert.equal(sections[1].heading, 'Lock a task');
});

test('render rewrites links inside tables', async () => {
	const { html } = await render('| Read |\n| ---- |\n| [Tasks](tasks.md) |\n');
	assert.match(html, /<div class="table-wrap"[^>]*><table>/);
	assert.match(html, /href="\/docs\/tasks"/);
});

test('wide tables retain column headers and expose labels in a narrow layout', async () => {
	const { html, sections } = await render(
		'| Key | Default | Why |\n| --- | --- | --- |\n| SIZE | 2 | Capacity |\n'
	);
	assert.match(html, /<table class="stack">/);
	assert.match(html, /<th scope="col">Default<\/th>/);
	assert.match(html, /<td data-label="Default">2<\/td>/);
	assert.match(html, /<td data-label="Why">Capacity<\/td>/);
	assert.equal(sections[0].text.match(/Default/g)?.length, 1);
});

test('stream paths can break between segments without altering search text', async () => {
	const { html, sections } = await render(
		'| Stream | Sends |\n| --- | --- |\n| `GET /tasks/{name}/logs` | Output |\n'
	);
	assert.match(html, /<table class="stack">/);
	assert.ok(html.includes('GET /tasks<wbr>/{name}<wbr>/logs'));
	assert.ok(sections[0].text.includes('GET /tasks/{name}/logs'));
});

test('alerts have a visible label and keep links', async () => {
	const { html } = await render('> [!WARNING]\n> See [tasks](tasks.md).');
	assert.match(html, /<strong>Warning<\/strong>/);
	assert.match(html, /href="\/docs\/tasks"/);
});

test('reference links stay on the current docs host with their query and hash', () => {
	assert.equal(
		route('https://boreas.zenkiet.dev/docs/api-reference?test#errors'),
		'/docs/api-reference?test#errors'
	);
	assert.equal(
		route('https://example.com/docs/api-reference'),
		'https://example.com/docs/api-reference'
	);
});
