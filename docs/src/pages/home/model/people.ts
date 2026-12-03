export interface Person {
	name: string;
	initial: string;
	color: string;
}

export const PEOPLE = {
	an: { name: 'an', initial: 'A', color: '#1d6fbf' },
	thao: { name: 'thao', initial: 'T', color: '#047857' },
	minh: { name: 'minh', initial: 'M', color: '#be3a68' },
	linh: { name: 'linh', initial: 'L', color: '#b65d00' }
} satisfies Record<string, Person>;
