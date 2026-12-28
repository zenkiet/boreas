const BODY: Record<string, string> = {
	'text/event-stream': 'Server-Sent Events, sent until the stream ends',
	'text/plain': 'Plain text',
	'text/markdown': 'Markdown',
	'image/*': 'The image itself'
};

export const bodyNote = (type?: string) => (type ? (BODY[type] ?? type) : 'No content');

const paragraphs = (text: string) =>
	text
		.split(/\n\s*\n/)
		.map((part) => part.trim())
		.filter(Boolean);

export const opening = (text: string) => {
	const [first = '', ...rest] = paragraphs(text);
	const cut = first.search(/(?<=\.)\s/);
	return cut < 0
		? { lead: first, rest }
		: { lead: first.slice(0, cut), rest: [first.slice(cut + 1), ...rest] };
};

export const inline = (text: string) =>
	text.split(/`([^`]+)`/).map((part, at) => ({ text: part, code: at % 2 === 1 }));

export const shown = (value: unknown) =>
	typeof value === 'string' ? value : JSON.stringify(value);
