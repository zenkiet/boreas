import type { Table } from '#shared/content';

import { docs } from './docs.ts';

const table = (heading: string): Table => {
	const section = docs
		.find(({ slug }) => slug === 'api')
		?.source.split(/^## /m)
		.find((part) => part.startsWith(heading));
	if (!section) throw new Error(`content/api.md has no "## ${heading}" section`);
	const [head = [], , ...rows] = section
		.split('\n')
		.filter((line) => line.startsWith('|'))
		.map((line) =>
			line
				.split('|')
				.slice(1, -1)
				.map((cell) => cell.trim().replaceAll('`', ''))
		);
	if (!rows.length) throw new Error(`content/api.md has no table under "## ${heading}"`);
	return { head, rows };
};

export const apiTokens = table('Authentication');

export const apiErrors = table('Requests and errors');

// Reuse the working pipeline example instead of the schema's all-zero placeholder digest.
export const deployCommand = docs
	.find(({ slug }) => slug === 'deploy-from-ci')
	?.source.match(/^```bash\n(curl [^\n]*\/deploy"[^`]*)\n```/m)?.[1];
