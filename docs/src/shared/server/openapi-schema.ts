import type { ApiField, Json } from '#shared/content';

export interface Schema {
	$ref?: string;
	type?: string;
	format?: string;
	description?: string;
	enum?: string[];
	example?: Json;
	default?: Json;
	nullable?: boolean;
	required?: string[];
	properties?: Record<string, Schema>;
	items?: Schema;
	additionalProperties?: Schema;
	minimum?: number;
	maximum?: number;
	minLength?: number;
	maxLength?: number;
	minItems?: number;
	maxItems?: number;
}

const FORMAT: Record<string, string> = {
	'date-time': '2026-01-02T03:04:05Z',
	uuid: '7f9c2b1e-4d3a-4c8e-9a51-2e6f0b7d8c14',
	email: 'ada@example.com',
	uri: 'https://example.com',
	password: 'change-me'
};

const span = (min: number | undefined, max: number | undefined, unit: string) => {
	if (min !== undefined && max !== undefined) return `${min} to ${max}${unit}`;
	if (max !== undefined) return `At most ${max}${unit}`;
	return min === undefined ? '' : `At least ${min}${unit}`;
};

const notes = (schema: Schema) =>
	[
		schema.description?.replace(/\.$/, ''),
		span(schema.minLength, schema.maxLength, ' characters'),
		span(schema.minimum, schema.maximum, ''),
		span(schema.minItems, schema.maxItems, ' items'),
		schema.default === undefined ? '' : `Defaults to ${JSON.stringify(schema.default)}`
	]
		.filter(Boolean)
		.map((note) => `${note}.`)
		.join(' ');

export const reader = (schemas: Record<string, Schema>) => {
	const resolve = (schema?: Schema): Schema => {
		if (!schema?.$ref) return schema ?? {};
		const found = schemas[schema.$ref.split('/').pop() ?? ''];
		if (!found)
			throw new Error(`api/openapi.yaml refers to ${schema.$ref}, which it does not define`);
		return resolve(found);
	};

	const element = (schema: Schema) => resolve(schema.type === 'array' ? schema.items : schema);

	const named = (schema: Schema): string => {
		if (schema.enum) return `enum<${schema.type}>`;
		if (schema.type === 'array') return `${typeOf(schema.items)}[]`;
		if (schema.additionalProperties) return `map<string, ${typeOf(schema.additionalProperties)}>`;
		return schema.format ? `${schema.type}<${schema.format}>` : (schema.type ?? 'any');
	};

	const typeOf = (raw?: Schema): string => {
		const schema = resolve(raw);
		return schema.nullable ? `${named(schema)} | null` : named(schema);
	};

	const field = (name: string, raw: Schema, required: boolean, depth: number): ApiField => {
		const schema = resolve(raw);
		const children = depth > 0 ? fields(element(schema), depth - 1) : [];
		return {
			name,
			type: typeOf(schema),
			required,
			description: notes(schema),
			...(element(schema).enum && { enum: element(schema).enum }),
			...(schema.example !== undefined && { example: schema.example }),
			...(children.length > 0 && { fields: children })
		};
	};

	const entries = ({ properties = {}, required = [] }: Schema) => {
		const at = (name: string) =>
			required.includes(name) ? required.indexOf(name) : required.length;
		return Object.entries(properties).sort(([a], [b]) => at(a) - at(b));
	};

	const fields = (raw: Schema | undefined, depth: number): ApiField[] => {
		const schema = resolve(raw);
		return entries(schema).map(([name, property]) =>
			field(name, property, !!schema.required?.includes(name), depth)
		);
	};

	const returned = (raw?: Schema) => {
		const properties = Object.entries(resolve(raw).properties ?? {});
		const [name, property] = properties.length === 1 ? properties[0] : [];
		const whole = resolve(property);
		return name && element(whole).properties
			? { wrapper: whole.type === 'array' ? `${name}[]` : name, fields: fields(element(whole), 1) }
			: { fields: fields(raw, 1) };
	};

	const shape = (schema: Schema, depth: number): Json => {
		const all = entries(schema);
		const told = all.filter(
			([name, property]) =>
				schema.required?.includes(name) || resolve(property).example !== undefined
		);
		return Object.fromEntries(
			(told.length ? told : all).map(([name, property]) => [name, sample(property, depth)])
		);
	};

	const sample = (raw?: Schema, depth = 0): Json => {
		const schema = resolve(raw);
		if (schema.example !== undefined) return schema.example;
		if (schema.enum) return schema.enum[0];
		if (schema.type === 'array') return depth > 1 ? [] : [sample(schema.items, depth + 1)];
		if (schema.type === 'object') return depth > 6 ? {} : shape(schema, depth + 1);
		if (schema.type === 'boolean') return false;
		if (schema.type === 'string') return FORMAT[schema.format ?? ''] ?? 'string';
		return schema.default ?? schema.minimum ?? 1;
	};

	return { resolve, field, fields, returned, sample };
};
