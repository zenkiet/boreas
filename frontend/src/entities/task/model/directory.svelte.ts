import { on } from 'svelte/events';

import { flattenTasks, listProjects } from '#shared/api';
import type { PublicProject } from '#shared/api';

const STREAM = '/api/v1/public/events/stream';
const CACHE_KEY = 'boreas:directory:v1';
const GAP = 2000;
const REOPEN = 10_000;
const TICK = 30_000;

const readCache = (): readonly PublicProject[] | undefined => {
	try {
		const raw = typeof sessionStorage !== 'undefined' ? sessionStorage.getItem(CACHE_KEY) : null;
		if (!raw) return undefined;
		const parsed: unknown = JSON.parse(raw);
		return Array.isArray(parsed) ? (parsed as PublicProject[]) : undefined;
	} catch {
		return undefined;
	}
};

const writeCache = (projects: readonly PublicProject[]) => {
	try {
		if (typeof sessionStorage !== 'undefined')
			sessionStorage.setItem(CACHE_KEY, JSON.stringify(projects));
	} catch {
		// Private browsing or quota full; skip caching.
	}
};

const initialCache = readCache();

class Directory {
	projects = $state.raw<readonly PublicProject[]>(initialCache ?? []);
	status = $state<'loading' | 'ready' | 'error'>(initialCache ? 'ready' : 'loading');
	fresh = $state(false);
	error = $state<string>();
	now = $state(Date.now());
	tasks = $derived(flattenTasks(this.projects));
	avatars = $derived.by<Readonly<Record<string, string>>>(() => {
		const map: Record<string, string> = {};
		for (const task of this.tasks) {
			if (task.avatars) Object.assign(map, task.avatars);
		}
		return map;
	});
	assigneeCounts = $derived.by(() => {
		const counts = new Map<string, number>();
		for (const task of this.tasks) {
			for (const name of task.assignees) counts.set(name, (counts.get(name) ?? 0) + 1);
		}
		return counts;
	});

	#timer: ReturnType<typeof setTimeout> | undefined;
	#inflight = false;
	#again = false;
	#last = 0;

	refresh() {
		if (this.#inflight) this.#again = true;
		if (this.#inflight || this.#timer !== undefined) return;
		const wait = Math.max(0, this.#last + GAP - Date.now());
		if (wait === 0) {
			this.#load();
			return;
		}
		this.#timer = setTimeout(() => {
			this.#timer = undefined;
			this.#load();
		}, wait);
	}

	#load() {
		this.#inflight = true;
		this.#last = Date.now();
		if (this.status === 'error') this.status = 'loading';
		listProjects()
			.then(
				(projects) => {
					this.projects = projects;
					this.status = 'ready';
					this.fresh = true;
					this.error = undefined;
					this.now = Date.now();
					writeCache(projects);
				},
				(error: Error) => {
					this.error = error.message;
					if (this.status === 'loading') this.status = 'error';
				}
			)
			.finally(() => {
				this.#inflight = false;
				if (!this.#again) return;
				this.#again = false;
				this.refresh();
			});
	}

	live(): () => void {
		let source: EventSource | undefined;
		let reopen: ReturnType<typeof setTimeout> | undefined;
		let skipInitialPing = true;
		const open = () => {
			source = new EventSource(STREAM);
			source.onmessage = () => {
				if (skipInitialPing) {
					skipInitialPing = false;
					return;
				}
				this.refresh();
			};
			source.onerror = () => {
				if (source?.readyState === EventSource.CLOSED) {
					skipInitialPing = false;
					reopen = setTimeout(open, REOPEN);
				}
			};
		};
		this.refresh();
		open();
		const tick = setInterval(() => {
			if (!document.hidden) this.now = Date.now();
		}, TICK);
		const offVisible = on(document, 'visibilitychange', () => {
			if (!document.hidden) this.now = Date.now();
		});
		return () => {
			source?.close();
			clearTimeout(reopen);
			clearInterval(tick);
			offVisible();
			clearTimeout(this.#timer);
			this.#timer = undefined;
			this.#again = false;
		};
	}
}

export const directory = new Directory();
