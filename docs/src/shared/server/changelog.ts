import type { Release } from '#shared/content';

import raw from '../../../../CHANGELOG.md?raw';

const RELEASE = /^## (v\S+) - (\d{4}-\d{2}-\d{2})$/;
const GROUP = /^#### (?:\p{Extended_Pictographic}️? )?(.+)$/u;
const CHANGE =
	/^- (?:\(\*\*(.+?)\*\*\) )?(?:\p{Extended_Pictographic}️? )?(.+) - \(([0-9a-f]{7,40})\) - /u;

// CHANGELOG.md is generated from commit subjects; these two read badly on a public page.
const REWORDED: Record<string, string> = {
	'45d3576': 'stop using injectBase',
	'5ff318a': 'read code by sourcebot context, with history, diff and blame'
};

const capital = (text: string) => text[0].toUpperCase() + text.slice(1);

export const releases: Release[] = [];

for (const line of raw.split('\n')) {
	const [release, group, change] = [RELEASE, GROUP, CHANGE].map((pattern) => pattern.exec(line));
	if (release) {
		const [, version, date] = release;
		const day = Temporal.PlainDate.from(date).toLocaleString('en-GB', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
		releases.push({ version, date, day, groups: [] });
	} else if (group) {
		releases.at(-1)?.groups.push({ title: capital(group[1].toLowerCase()), changes: [] });
	} else if (change) {
		const [, scope, text, commit] = change;
		releases
			.at(-1)
			?.groups.at(-1)
			?.changes.push({ scope, text: capital(REWORDED[commit] ?? text), commit });
	} else if (/^(?:#{2,4}|-) /.test(line) && line !== '- - -') {
		throw new Error(`CHANGELOG.md has a line the changelog page cannot read: "${line}"`);
	}
}
