import type { Json, Method } from '#shared/content';

export interface Call {
	method: Method;
	url: string;
	token?: string;
	json?: Json;
	file?: { name: string; type: string };
	stream?: boolean;
}

const quote = (text: string) => `'${text.replaceAll("'", "'\\''")}'`;

export const curl = ({ method, url, token, json, file, stream }: Call) =>
	[
		`curl ${stream ? '-fsSN' : '-fsS'}${method === 'GET' ? '' : ` -X ${method}`}`,
		`"${url}"`,
		token && `-H "Authorization: Bearer ${token}"`,
		json !== undefined && "-H 'Content-Type: application/json'",
		json !== undefined && `-d ${quote(JSON.stringify(json, null, 2).replaceAll('\n', '\n  '))}`,
		file && `-H ${quote(`Content-Type: ${file.type}`)}`,
		file && `--data-binary ${quote(`@${file.name}`)}`
	]
		.filter(Boolean)
		.join(' \\\n  ');
