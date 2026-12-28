import { DEV_STATUSES, DEV_STATUS_LABEL } from '#shared/api';
import type { DevStatus, DirectoryTask, PublicTask } from '#shared/api';
import { byName } from '#shared/lib';

import { isUnassigned, NONE } from './scope.ts';

export type GroupBy = 'status' | 'project' | 'person';

export interface TaskGroup {
	readonly kind: 'status' | 'project' | 'person' | 'none' | 'private';
	readonly key: string;
	readonly label: string;
	readonly tasks: DirectoryTask[];
	readonly status?: DevStatus;
}

export const people = <T extends PublicTask>(tasks: readonly T[]): [string, T[]][] => {
	const map = new Map<string, T[]>();
	for (const task of tasks) {
		for (const name of task.assignees) {
			let list = map.get(name);
			if (!list) map.set(name, (list = []));
			list.push(task);
		}
	}
	return [...map.entries()].sort(([a], [b]) => byName(a, b));
};

const groupByStatus = (tasks: readonly DirectoryTask[]): Record<DevStatus, DirectoryTask[]> => {
	const map: Record<DevStatus, DirectoryTask[]> = { blocked: [], in_progress: [], ready: [] };
	for (const task of tasks) map[task.devStatus].push(task);
	return map;
};

const grouping: Record<
	GroupBy,
	(
		tasks: readonly DirectoryTask[],
		projects: readonly { slug: string; name: string }[]
	) => TaskGroup[]
> = {
	status: (tasks) => {
		const byStatus = groupByStatus(tasks);
		return DEV_STATUSES.map((status) => ({
			kind: 'status',
			key: status,
			label: DEV_STATUS_LABEL[status],
			tasks: byStatus[status],
			status
		}));
	},
	project: (tasks, projects) => {
		const byProject = Map.groupBy(tasks, (task) => task.project.slug);
		return projects.map(({ slug, name }) => ({
			kind: 'project',
			key: slug,
			label: name,
			tasks: byProject.get(slug) ?? []
		}));
	},
	person: (tasks) => {
		const unassigned: DirectoryTask[] = [];
		const locked: DirectoryTask[] = [];
		for (const task of tasks) {
			if (task.locked) locked.push(task);
			else if (isUnassigned(task)) unassigned.push(task);
		}
		return [
			...people(tasks).map(([name, own]): TaskGroup => ({
				kind: 'person',
				key: name,
				label: name,
				tasks: own
			})),
			{ kind: 'none', key: NONE, label: 'Unassigned', tasks: unassigned },
			{ kind: 'private', key: 'private', label: 'Private', tasks: locked }
		];
	}
};

export const groupTasks = (
	tasks: readonly DirectoryTask[],
	by: GroupBy,
	projects: readonly { slug: string; name: string }[]
): TaskGroup[] => grouping[by](tasks, projects).filter((group) => group.tasks.length);

export const columns = (tasks: readonly DirectoryTask[], status: DevStatus | 'all') => {
	const byStatus = groupByStatus(tasks);
	return DEV_STATUSES.filter((each) => status === 'all' || each === status).map((each) => ({
		status: each,
		tasks: byStatus[each]
	}));
};
