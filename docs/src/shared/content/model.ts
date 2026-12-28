export interface Heading {
	id: string;
	text: string;
	depth: 2 | 3;
}

export interface Section {
	id: string;
	heading: string;
	text: string;
}

export interface Doc {
	slug: string;
	title: string;
	description: string;
	group: string;
	html: string;
	headings: Heading[];
	sections: Section[];
	source: string;
}

export interface NavItem {
	slug: string;
	title: string;
}

export interface NavGroup {
	title: string;
	items: NavItem[];
}

export interface Hit {
	href: string;
	title: string;
	crumb: string;
	text: string;
	section: boolean;
}

export interface Support {
	baseURL: string;
	inboxID: string;
}

interface Change {
	scope?: string;
	text: string;
	commit: string;
}

export interface Release {
	version: string;
	date: string;
	day: string;
	groups: { title: string; changes: Change[] }[];
}
