import { PEOPLE, type Person } from './people.ts';

export interface Pipe {
	kind: 'failed' | 'idle' | 'running' | 'deployed';
	label: string;
}

export interface Row {
	id: string;
	text: string;
	project: string;
	person: Person;
	pipe: Pipe;
	time: string;
}

const NO_PIPELINE: Pipe = { kind: 'idle', label: 'No pipeline' };

export const PROJECTS = [
	{ mark: 'BO', name: 'Back Office', count: 2 },
	{ mark: 'CA', name: 'Checkout API', count: 3 },
	{ mark: 'L', name: 'Loyalty', count: 2 },
	{ mark: 'RA', name: 'Rider App', count: 2 },
	{ mark: 'S', name: 'Storefront', count: 5 }
];

export const TEAM = [
	{ person: PEOPLE.an, count: 4 },
	{ person: PEOPLE.thao, count: 3 },
	{ person: PEOPLE.minh, count: 3 }
];

export const FILTERS = [
	{ kind: 'blocked', label: 'Blocked', count: 2 },
	{ kind: 'progress', label: 'In progress', count: 5 },
	{ kind: 'ready', label: 'Ready', count: 7 }
] as const;

const BLOCKED: Row[] = [
	{
		id: 'loy-12',
		text: 'Points expiry reminder email',
		project: 'loyalty',
		person: PEOPLE.an,
		pipe: { kind: 'failed', label: 'Build failed · Test' },
		time: '1m'
	},
	{
		id: 'web-527',
		text: 'Fix tax rounding on split orders',
		project: 'storefront',
		person: PEOPLE.an,
		pipe: NO_PIPELINE,
		time: '1m'
	}
];

const IN_PROGRESS: Row[] = [
	{
		id: 'web-519',
		text: 'Gift cards in the cart',
		project: 'storefront',
		person: PEOPLE.minh,
		pipe: NO_PIPELINE,
		time: '1m'
	},
	{
		id: 'rider-207',
		text: 'Dark mode',
		project: 'rider-app',
		person: PEOPLE.thao,
		pipe: { kind: 'running', label: 'Image · 85%' },
		time: '2m'
	},
	{
		id: 'web-523',
		text: 'Faster product search',
		project: 'storefront',
		person: PEOPLE.thao,
		pipe: { kind: 'running', label: 'Test · 60%' },
		time: '2m'
	}
];

export const GROUPS = [
	{ ...FILTERS[0], rows: BLOCKED },
	{ ...FILTERS[1], rows: IN_PROGRESS }
];
