import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { readApi } from './openapi-model.ts';

const api = readApi(readFileSync(new URL('../../../../api/openapi.yaml', import.meta.url), 'utf8'));
const operations = api.groups.flatMap((group) => group.operations);

test('readApi groups every operation once, in a fixed order', () => {
	assert.equal(api.base, '/api/v1');
	assert.deepEqual(
		api.groups.map((group) => group.title),
		[
			'Auth',
			'Projects',
			'Tasks',
			'Notifications',
			'Bora',
			'Registry credentials',
			'Users',
			'Public',
			'Health'
		]
	);
	assert.equal(new Set(operations.map((operation) => operation.slug)).size, operations.length);
	assert.deepEqual(
		api.groups[2].operations
			.slice(2, 7)
			.map(({ method, path }) => `${method} ${path.split('/tasks')[1]}`),
		['GET /{name}', 'PATCH /{name}', 'DELETE /{name}', 'PUT /{name}/state', 'POST /{name}/deploy']
	);
});

test('readApi resolves an operation into fields and examples', () => {
	const deploy = operations.find(({ slug }) => slug === 'post-projects-project-tasks-name-deploy');
	assert.ok(deploy?.auth);
	assert.equal(deploy.sample, '/api/v1/projects/demo/tasks/web/deploy');
	assert.deepEqual(
		deploy.pathParams.map(({ name, required }) => [name, required]),
		[
			['project', true],
			['name', true]
		]
	);
	assert.deepEqual(
		deploy.body?.fields.map(({ name, required }) => [name, required]),
		[
			['image', true],
			['repository', false],
			['revision', false]
		]
	);
	assert.match(JSON.stringify(deploy.body?.example), /"image":"ghcr\.io\/acme\/web@sha256:0{64}"/);
	const [ok, , unauthorized] = deploy.responses;
	assert.equal(ok.wrapper, 'task');
	const build = ok.fields.find(({ name }) => name === 'build');
	const state = build?.fields?.find(({ name }) => name === 'state');
	assert.equal(state?.type, 'enum<string>');
	assert.deepEqual(state?.enum, ['running', 'success', 'failure', 'canceled']);
	assert.deepEqual(unauthorized.example, { error: 'unauthorized' });
});
