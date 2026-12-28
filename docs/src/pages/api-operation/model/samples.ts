import type { ApiOperation, Json } from '#shared/content';

import { curl } from './curl.ts';
import type { Syntax } from './highlight.ts';

export interface Sample {
	id: string;
	label: string;
	syntax: Syntax;
	code: string;
}

interface Style {
	key: (name: string) => string;
	words: Record<string, string>;
	step: string;
}

const JS: Style = {
	key: (name) => (/^[A-Za-z_$][\w$]*$/.test(name) ? name : JSON.stringify(name)),
	words: { true: 'true', false: 'false', null: 'null' },
	step: '  '
};

const PY: Style = {
	key: (name) => JSON.stringify(name),
	words: { true: 'True', false: 'False', null: 'None' },
	step: '    '
};

const FILE = { name: 'image.png', type: 'image/png' };

const FAIL = 'if err != nil {\n\tlog.Fatal(err)\n}';

const lines = (...parts: (string | false | undefined)[]) =>
	parts.filter((part) => typeof part === 'string').join('\n');

const print = (value: Json, style: Style, pad: string): string => {
	if (value === null || typeof value === 'boolean') return style.words[String(value)];
	if (typeof value !== 'object') return JSON.stringify(value);
	const inner = pad + style.step;
	const rows = Array.isArray(value)
		? value.map((item) => print(item, style, inner))
		: Object.entries(value).map(
				([name, item]) => `${style.key(name)}: ${print(item, style, inner)}`
			);
	const [open, close] = Array.isArray(value) ? '[]' : '{}';
	return rows.length
		? `${open}\n${rows.map((row) => `${inner}${row},\n`).join('')}${pad}${close}`
		: open + close;
};

const facts = (operation: ApiOperation) => {
	const ok = operation.responses.find(({ status }) => status < '300');
	const type = ok?.type ?? '';
	return {
		done: `http.Status${(ok?.description ?? 'OK').replaceAll(' ', '')}`,
		json: operation.body?.example,
		file: operation.body && operation.body.example === undefined ? FILE : undefined,
		name: ok?.wrapper?.replace('[]', ''),
		reads: type.includes('json')
			? 'json'
			: type === 'text/event-stream'
				? 'stream'
				: type.startsWith('text/')
					? 'text'
					: type
						? 'bytes'
						: 'none'
	};
};

const javascript = (operation: ApiOperation) => {
	const { json, file, name, reads } = facts(operation);
	const headers = lines(
		operation.auth && '    Authorization: `Bearer ${process.env.BOREAS_TOKEN}`,',
		json !== undefined && '    "Content-Type": "application/json",',
		file && `    "Content-Type": "${file.type}",`
	);
	const options = lines(
		operation.method !== 'GET' && `  method: "${operation.method}",`,
		headers !== '' && `  headers: {\n${headers}\n  },`,
		json !== undefined && `  body: JSON.stringify(${print(json, JS, '  ')}),`,
		file && `  body: await readFile("${file.name}"),`
	);
	return lines(
		file && 'import { readFile } from "node:fs/promises";\n',
		'const base = process.env.BOREAS_URL;\n',
		`const res = await fetch(\`\${base}${operation.sample}\`${options && `, {\n${options}\n}`});`,
		'if (!res.ok) throw new Error(`Request failed: ${res.status}`);',
		reads === 'json' && `const ${name ? `{ ${name} }` : 'data'} = await res.json();`,
		reads === 'text' && 'const text = await res.text();',
		reads === 'bytes' && 'const image = await res.blob();',
		reads === 'stream' &&
			'const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();'
	);
};

const python = (operation: ApiOperation) => {
	const { json, file, name, reads } = facts(operation);
	const headers = lines(
		operation.auth && '        "Authorization": "Bearer " + os.environ["BOREAS_TOKEN"],',
		file && `        "Content-Type": "${file.type}",`
	);
	return lines(
		'import os',
		'import requests\n',
		'base = os.environ["BOREAS_URL"]',
		`res = requests.${operation.method.toLowerCase()}(`,
		`    f"{base}${operation.sample}",`,
		headers !== '' && `    headers={\n${headers}\n    },`,
		json !== undefined && `    json=${print(json, PY, '    ')},`,
		file && `    data=open("${file.name}", "rb"),`,
		reads === 'stream' && '    stream=True,',
		')',
		'res.raise_for_status()',
		reads === 'json' && (name ? `${name} = res.json()["${name}"]` : 'data = res.json()'),
		reads === 'text' && 'text = res.text',
		reads === 'bytes' && 'image = res.content',
		reads === 'stream' && 'for line in res.iter_lines():\n    print(line.decode())'
	);
};

const go = (operation: ApiOperation) => {
	const { done, json, file, reads } = facts(operation);
	const text = JSON.stringify(json, null, 2) ?? '';
	return lines(
		'base := os.Getenv("BOREAS_URL")',
		json !== undefined &&
			`body := strings.NewReader(${text.includes('`') ? JSON.stringify(text) : `\`${text}\``})`,
		file && `body, err := os.Open("${file.name}")\n${FAIL}`,
		'',
		`req, err := http.NewRequest(http.Method${operation.method.charAt(0)}${operation.method.slice(1).toLowerCase()},`,
		`\tbase+"${operation.sample}", ${operation.body ? 'body' : 'nil'})`,
		FAIL,
		operation.auth && 'req.Header.Set("Authorization", "Bearer "+os.Getenv("BOREAS_TOKEN"))',
		json !== undefined && 'req.Header.Set("Content-Type", "application/json")',
		file && `req.Header.Set("Content-Type", "${file.type}")`,
		'',
		'res, err := http.DefaultClient.Do(req)',
		FAIL,
		'defer res.Body.Close()',
		`if res.StatusCode != ${done} {`,
		'\tlog.Fatalf("request failed: %s", res.Status)',
		'}',
		reads !== 'bytes' && reads !== 'none' && 'io.Copy(os.Stdout, res.Body)'
	);
};

export const samples = (operation: ApiOperation): Sample[] => {
	const { json, file, reads } = facts(operation);
	const shell =
		operation.deployCommand ??
		curl({
			method: operation.method,
			url: `$BOREAS_URL${operation.sample}`,
			token: operation.auth ? '$BOREAS_TOKEN' : undefined,
			json,
			file,
			stream: reads === 'stream'
		});
	return [
		{ id: 'curl', label: 'cURL', syntax: 'sh', code: shell },
		{ id: 'js', label: 'JavaScript', syntax: 'js', code: javascript(operation) },
		{ id: 'py', label: 'Python', syntax: 'py', code: python(operation) },
		{ id: 'go', label: 'Go', syntax: 'go', code: go(operation) }
	];
};
