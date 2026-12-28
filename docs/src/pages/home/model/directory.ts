const BACK_OFFICE = { name: 'Back Office', slug: 'back-office', mark: 'BO' };
const CHECKOUT = { name: 'Checkout API', slug: 'checkout-api', mark: 'CA' };
const LOYALTY = { name: 'Loyalty', slug: 'loyalty', mark: 'L' };
const RIDER = { name: 'Rider App', slug: 'rider-app', mark: 'RA' };
const STOREFRONT = { name: 'Storefront', slug: 'storefront', mark: 'S' };

const AN = { name: 'an', color: '#2563af' };
const THAO = { name: 'thao', color: '#047857' };
const MINH = { name: 'minh', color: '#be3a68' };

export const STATUSES = [
	{ kind: 'progress', label: 'In progress' },
	{ kind: 'ready', label: 'Ready' },
	{ kind: 'blocked', label: 'Blocked' }
] as const;

interface Stage {
	kind: 'failed' | 'idle' | 'running' | 'deployed';
	label: string;
}

export interface Task {
	id: string;
	description: string;
	project: { name: string; slug: string; mark: string };
	person: { name: string; color: string };
	status: (typeof STATUSES)[number]['kind'];
	pipeline: Stage[];
	updated: string;
}

const DEPLOYED: Stage = { kind: 'deployed', label: 'Deployed' };
const TASKS: Task[] = [
	{
		id: 'web-523',
		description: 'Faster product search',
		project: STOREFRONT,
		person: THAO,
		status: 'progress',
		pipeline: [
			{ kind: 'running', label: 'Test · 60%' },
			{ kind: 'running', label: 'Image · 30%' },
			{ kind: 'running', label: 'Image · 85%' },
			{ kind: 'running', label: 'Deploying' },
			DEPLOYED
		],
		updated: '1m'
	},
	{
		id: 'rider-207',
		description: 'Dark mode',
		project: RIDER,
		person: MINH,
		status: 'progress',
		pipeline: [
			{ kind: 'running', label: 'Image · 85%' },
			{ kind: 'running', label: 'Deploying' },
			DEPLOYED,
			{ kind: 'running', label: 'Test · 25%' },
			{ kind: 'running', label: 'Test · 90%' }
		],
		updated: '2m'
	},
	{
		id: 'web-519',
		description: 'Gift cards in the cart',
		project: STOREFRONT,
		person: MINH,
		status: 'ready',
		pipeline: [DEPLOYED],
		updated: '3m'
	},
	{
		id: 'pay-88',
		description: 'Apple Pay at checkout',
		project: CHECKOUT,
		person: AN,
		status: 'ready',
		pipeline: [DEPLOYED],
		updated: '4m'
	},
	{
		id: 'loy-12',
		description: 'Points expiry reminder',
		project: LOYALTY,
		person: AN,
		status: 'blocked',
		pipeline: [{ kind: 'failed', label: 'Tests failed' }],
		updated: '5m'
	},
	{
		id: 'ops-31',
		description: 'Export orders to CSV',
		project: BACK_OFFICE,
		person: THAO,
		status: 'blocked',
		pipeline: [{ kind: 'idle', label: 'No pipeline' }],
		updated: '8m'
	}
];

export const ALL = { name: 'All tasks', tasks: TASKS };
export const PROJECTS = [BACK_OFFICE, CHECKOUT, LOYALTY, RIDER, STOREFRONT].map((project) => ({
	...project,
	tasks: TASKS.filter((task) => task.project === project)
}));
export const TEAM = [AN, MINH, THAO].map((person) => ({
	...person,
	tasks: TASKS.filter((task) => task.person === person)
}));

export const taskPath = ({ project, id }: Task) => `/${project.slug}/${id}/`;
