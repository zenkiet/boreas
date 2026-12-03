import type { ApiField, ApiOperation, Json } from '#shared/content';

import { curl, type Call } from './curl.ts';
import { shown } from './text.ts';

const KEY = 'boreas-docs-server';
const KEPT = 200_000;

const attempt = <T>(action: () => T) => {
	try {
		return action();
	} catch {
		return undefined;
	}
};

const isRecord = (value?: Json): value is Record<string, Json> =>
	typeof value === 'object' && value !== null && !Array.isArray(value);

class Connection {
	server = $state('http://localhost:8080');
	token = $state('');

	restore = () => {
		const saved = attempt(() => localStorage.getItem(KEY));
		if (saved) this.server = saved;
	};

	point = (server: string) => {
		this.server = server;
		attempt(() => localStorage.setItem(KEY, server));
	};
}

export const connection = new Connection();

const seed = (fields: ApiField[]) =>
	Object.fromEntries(
		fields.map(({ name, required, example }) => [
			name,
			required && example !== undefined ? shown(example) : ''
		])
	);

const typed = ({ type }: ApiField, text: string): Json => {
	if (type.startsWith('boolean')) return text === 'true';
	if (/^(integer|number)/.test(type)) return Number.isNaN(Number(text)) ? text : Number(text);
	if (/^(string|enum)/.test(type) && !type.includes('[]')) return text;
	try {
		return JSON.parse(text);
	} catch {
		return text;
	}
};

// Local Network Access: naming the address space lets an https page call a local http server
// once the visitor allows it, instead of the request failing as mixed content.
const addressSpace = (url: string) => {
	const host = new URL(url).hostname;
	if (/^(localhost|127(\.\d+){3}|\[::1\])$/.test(host)) return 'loopback';
	if (
		/^(10(\.\d+){3}|192\.168(\.\d+){2}|172\.(1[6-9]|2\d|3[01])(\.\d+){2}|169\.254(\.\d+){2}|.+\.local)$/.test(
			host
		)
	)
		return 'local';
	return undefined;
};

export class Playground {
	operation: ApiOperation;
	path = $state<Record<string, string>>({});
	query = $state<Record<string, string>>({});
	form = $state<Record<string, string>>({});
	mode = $state('form');
	draft = $state('');
	parsed = $state<Json>({});
	invalid = $state(false);
	file = $state<File>();
	state = $state<'idle' | 'sending' | 'reading' | 'done' | 'failed'>('idle');
	reply = $state({ ok: false, label: '', type: '', ms: 0, text: '' });

	#abort?: AbortController;

	constructor(operation: ApiOperation) {
		this.operation = operation;
		this.path = seed(operation.pathParams);
		this.query = seed(operation.queryParams);
		this.form = seed(operation.body?.fields ?? []);
	}

	get json() {
		return this.operation.body?.example !== undefined;
	}

	body = $derived.by((): Json => {
		if (this.mode === 'json') return this.parsed;
		return Object.fromEntries(
			(this.operation.body?.fields ?? []).flatMap((field) => {
				const text = this.form[field.name]?.trim();
				return text ? [[field.name, typed(field, text)]] : [];
			})
		);
	});

	call = $derived.by((): Call => {
		const { method, path, queryParams, responses, auth } = this.operation;
		const query = queryParams
			.filter(({ name }) => this.query[name]?.trim())
			.map(({ name }) => `${name}=${encodeURIComponent(this.query[name].trim())}`);
		return {
			method,
			url:
				connection.server.trim().replace(/\/+$/, '') +
				path.replace(
					/\{(\w+)\}/g,
					(whole, name) => encodeURIComponent(this.path[name]?.trim() ?? '') || whole
				) +
				(query.length ? `?${query.join('&')}` : ''),
			token: auth ? connection.token.trim() : undefined,
			json: this.json ? this.body : undefined,
			file: this.file && { name: this.file.name, type: this.file.type },
			stream: responses.some(({ type }) => type === 'text/event-stream')
		};
	});

	command = $derived.by(() =>
		curl({
			...this.call,
			token: this.operation.auth ? this.call.token || '$BOREAS_TOKEN' : undefined
		})
	);

	edit = (mode: string) => {
		if (mode === this.mode) return;
		if (mode === 'json') {
			this.parsed = this.body;
			this.draft = JSON.stringify(this.body, null, 2);
			this.invalid = false;
		}
		this.mode = mode;
	};

	type = (text: string) => {
		this.draft = text;
		const value = attempt((): Json => JSON.parse(text));
		this.invalid = !isRecord(value);
		if (!isRecord(value)) return;
		this.parsed = value;
		this.form = Object.fromEntries(
			(this.operation.body?.fields ?? []).map(({ name }) => [
				name,
				name in value ? shown(value[name]) : ''
			])
		);
	};

	stop = () => this.#abort?.abort();

	send = async () => {
		this.stop();
		const abort = (this.#abort = new AbortController());
		const { method, url, token, json, file } = this.call;
		const started = performance.now();
		this.state = 'sending';
		try {
			const response = await fetch(url, {
				method,
				signal: abort.signal,
				targetAddressSpace: addressSpace(url),
				headers: {
					...(token && { authorization: `Bearer ${token}` }),
					...(json !== undefined && { 'content-type': 'application/json' }),
					...(file && { 'content-type': file.type })
				},
				body: json === undefined ? this.file : JSON.stringify(json)
			});
			const type = response.headers.get('content-type')?.split(';')[0] ?? '';
			this.reply = {
				ok: response.ok,
				label: `${response.status} ${response.statusText}`.trim(),
				type,
				ms: Math.round(performance.now() - started),
				text: ''
			};
			this.state = 'reading';
			await this.#read(response, type);
			this.state = 'done';
		} catch {
			if (this.#abort !== abort) return;
			// A reply that breaks off keeps what arrived; only a request that never got one failed.
			if (this.state === 'reading') this.state = 'done';
			else this.state = abort.signal.aborted ? 'idle' : 'failed';
		}
	};

	#read = async (response: Response, type: string) => {
		if (type && !/^text\/|json/.test(type)) {
			this.reply.text = `${(await response.blob()).size} bytes of ${type}`;
			return;
		}
		const reader = response.body?.pipeThrough(new TextDecoderStream()).getReader();
		while (reader) {
			const { value, done } = await reader.read();
			if (done) break;
			this.reply.text = (this.reply.text + value).slice(-KEPT);
		}
		if (type.includes('json'))
			this.reply.text =
				attempt(() => JSON.stringify(JSON.parse(this.reply.text), null, 2)) ?? this.reply.text;
	};
}
