import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { page } from '$app/state';

import { DEV_STATUSES } from '#shared/api';
import type { DevStatus } from '#shared/api';

import type { GroupBy } from './groups.ts';

type Patch = Partial<Record<'person' | 'q' | 'status' | 'group' | 'view' | 'task', string>>;

let pending = $state<{ href: string; patch: Patch }>();
let syncTimer: ReturnType<typeof setTimeout> | undefined;
let inflight = 0;

const activePatch = (): Patch =>
	pending && (inflight > 0 || pending.href === page.url.href) ? pending.patch : {};

const read = (key: keyof Patch): string => {
	const draft = activePatch();
	if (key in draft) return draft[key] ?? '';
	return page.url.searchParams.get(key) ?? '';
};

const oneOf = <T extends string>(value: string, options: readonly T[], fallback: T): T =>
	options.find((option) => option === value) ?? fallback;

export const urlState = {
	get project() {
		return page.params.project ?? '';
	},
	get person() {
		return read('person');
	},
	get q() {
		return read('q');
	},
	get status(): DevStatus | 'all' {
		return oneOf(read('status'), DEV_STATUSES, 'all');
	},
	get group(): GroupBy {
		return oneOf<GroupBy>(read('group'), ['project', 'person'], 'status');
	},
	get view() {
		return oneOf(read('view'), ['board'], 'list');
	},
	get task() {
		return read('task');
	}
};

const pathOf = (patch: Patch, project: string) => {
	const merged = { ...Object.fromEntries(page.url.searchParams), ...activePatch(), ...patch };
	const search = new URLSearchParams(
		Object.entries(merged).filter((entry): entry is [string, string] => !!entry[1])
	).toString();
	return `${encodeURIComponent(project)}${search ? `?${search}` : ''}`;
};

export const hrefWith = (patch: Patch, project = urlState.project) =>
	resolve(pathOf(patch, project));

const settle = () => {
	inflight--;
	if (inflight === 0 && syncTimer === undefined) pending = undefined;
};

const shallowGo = (replace: boolean) => {
	inflight++;
	return goto(resolve(pathOf({}, urlState.project)), {
		state: page.state,
		shallow: true,
		replace
	}).finally(settle);
};

const commitReplace = () => {
	syncTimer = undefined;
	if (!pending || (inflight === 0 && pending.href !== page.url.href)) return;
	void shallowGo(true);
};

export const replaceWith = (patch: Patch, debounceMs = 0) => {
	const next = { ...activePatch(), ...patch };
	pending = { href: page.url.href, patch: next };
	clearTimeout(syncTimer);
	syncTimer = undefined;
	if (debounceMs > 0) {
		syncTimer = setTimeout(commitReplace, debounceMs);
		return;
	}
	commitReplace();
};

export const resetFilters = () => {
	clearTimeout(syncTimer);
	syncTimer = undefined;
	if (!urlState.project) {
		replaceWith({ q: '', status: '', person: '' });
		return;
	}
	pending = undefined;
	void goto(resolve(pathOf({ q: '', status: '', person: '' }, '')), { reset: false });
};

export const showProject = (project: string) => {
	clearTimeout(syncTimer);
	syncTimer = undefined;
	return goto(resolve(pathOf({ person: '' }, project)), { reset: false });
};

let pushed = '';

export const openTask = (key: string) => {
	clearTimeout(syncTimer);
	syncTimer = undefined;
	pending = { href: page.url.href, patch: { ...activePatch(), task: key } };
	void shallowGo(false).then(() => {
		pushed = page.url.href;
	});
};

export const switchTask = (key: string) => {
	const own = pushed === page.url.href;
	clearTimeout(syncTimer);
	syncTimer = undefined;
	pending = { href: page.url.href, patch: { ...activePatch(), task: key } };
	void shallowGo(true).then(() => {
		if (own) pushed = page.url.href;
	});
};

export const closeTask = () => {
	if (pushed !== page.url.href) return replaceWith({ task: '' });
	pushed = '';
	history.back();
};

type Hop = { url: URL } | null;

export const switchesView = ({ from, to }: { from: Hop; to: Hop }) =>
	!!from &&
	!!to &&
	!to.url.searchParams.has('task') &&
	(from.url.pathname !== to.url.pathname ||
		from.url.searchParams.get('person') !== to.url.searchParams.get('person'));

const scoped = (hop: Hop) =>
	!!hop && (hop.url.pathname !== '/' || hop.url.searchParams.has('person'));

export const directionOf = ({ from, to, delta }: { from: Hop; to: Hop; delta?: number | null }) => {
	if (delta) return delta < 0 ? 'back' : 'forward';
	if (scoped(to) === scoped(from)) return undefined;
	return scoped(to) ? 'forward' : 'back';
};
