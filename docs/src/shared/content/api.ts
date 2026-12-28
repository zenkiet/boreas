export type Json = string | number | boolean | null | Json[] | { [key: string]: Json };

export type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export interface ApiField {
	name: string;
	type: string;
	required: boolean;
	description: string;
	enum?: string[];
	example?: Json;
	fields?: ApiField[];
}

export interface ApiBody {
	type: string;
	fields: ApiField[];
	example?: Json;
}

export interface ApiResponse {
	status: string;
	description: string;
	type?: string;
	wrapper?: string;
	fields: ApiField[];
	example?: Json;
}

export interface ApiOperation {
	slug: string;
	group: string;
	method: Method;
	path: string;
	summary: string;
	description: string;
	auth: boolean;
	pathParams: ApiField[];
	queryParams: ApiField[];
	body?: ApiBody;
	responses: ApiResponse[];
	sample: string;
	deployCommand?: string;
}

interface ApiGroup {
	title: string;
	operations: ApiOperation[];
}

export interface Api {
	title: string;
	description: string;
	base: string;
	security: string;
	groups: ApiGroup[];
}

export type ApiNavItem = Pick<ApiOperation, 'slug' | 'method' | 'path' | 'summary'>;

export interface ApiNavGroup {
	title: string;
	items: ApiNavItem[];
}

export interface Table {
	head: string[];
	rows: string[][];
}
