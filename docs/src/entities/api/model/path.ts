export interface PathPart {
	text: string;
	kind: 'slash' | 'param' | 'name';
}

export const pathParts = (path: string, values: Record<string, string> = {}): PathPart[] =>
	path
		.split(/(\/|\{\w+\})/)
		.filter(Boolean)
		.map((text) => {
			if (text === '/') return { text, kind: 'slash' };
			if (!text.startsWith('{')) return { text, kind: 'name' };
			return { text: values[text.slice(1, -1)]?.trim() || text, kind: 'param' };
		});

export const shortPath = (path: string) => {
	const parts = path
		.replace(/^\/api\/v\d+/, '')
		.split('/')
		.slice(1);
	return parts.length > 3 ? `…/${parts.slice(-3).join('/')}` : `/${parts.join('/')}`;
};
