import assert from 'node:assert/strict';
import { test } from 'node:test';

import { createSearch } from './search-index.ts';

const hits = [
	{
		href: '/docs/changelog#v1.38.2',
		title: 'v1.38.2',
		crumb: 'Changelog › 15 Dec 2026',
		text: 'Bug fixes · Handle concurrency',
		section: true
	},
	{
		href: '/docs/configuration#settings',
		title: 'Get started',
		crumb: 'Guides › Start',
		text: 'POST /api/v1/tasks and BOREAS_LOG_LEVEL',
		section: false
	},
	{
		href: '/docs/configuration#server',
		title: 'Server',
		crumb: 'Guides › Operate',
		text: 'Server\nBOREAS_LOG_LEVEL\ninfo\nLog level\n\nBOREAS_PORT\n8080',
		section: true
	},
	{
		href: '/docs/api-reference/tasks',
		title: 'Create a task',
		crumb: 'API reference › Tasks',
		text: 'POST /api/v1/tasks\nCreate a task',
		section: false
	}
];
const search = createSearch(hits);

test('a release number selects only its changelog entry', () => {
	for (const version of ['v1.38.2', '1.38.2', 'V1.38.2']) {
		const results = search(version);
		assert.equal(results.length, 1);
		assert.equal(results[0].href, hits[0].href);
		assert.match(results[0].snippet ?? '', /concurrency/);
	}
	assert.deepEqual(search('v1.38.4'), []);
});

test('a setting shows its configuration row ahead of mentions', () => {
	const [setting] = search('boreas_log_level');
	assert.equal(setting.href, hits[2].href);
	assert.equal(setting.snippet, 'BOREAS_LOG_LEVEL info Log level');
});

test('a literal path prefers the operation and exposes its method', () => {
	for (const query of ['POST /api/v1/tasks', '/api/v1/tasks', 'POST /tasks', '/tasks']) {
		const [result] = search(query);
		assert.equal(result.href, hits[3].href);
		assert.equal(result.snippet, 'POST /api/v1/tasks');
	}
});
