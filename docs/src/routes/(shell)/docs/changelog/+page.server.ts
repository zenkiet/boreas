import type { Heading } from '#shared/content';
import { releases } from '#shared/server';

const headings: Heading[] = releases
	.filter(({ date }, index) => date.slice(0, 7) !== releases[index - 1]?.date.slice(0, 7))
	.map(({ version, date }) => ({
		id: version,
		text: Temporal.PlainDate.from(date).toLocaleString('en-GB', { month: 'long', year: 'numeric' }),
		depth: 2
	}));

export const load = () => ({ releases, headings });
