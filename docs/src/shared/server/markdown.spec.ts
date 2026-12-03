import assert from 'node:assert/strict';
import { test } from 'node:test';

import { lead, render } from './markdown.ts';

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
