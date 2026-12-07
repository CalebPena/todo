import type { Todo } from './todo';

export type RankingSort = 'time' | 'value' | 'mix';
export type RankingSortState = { sortBy: RankingSort };
export const rankingSortContext = Symbol('task-ranking-sort');

export function sortTasks(todos: Todo[], sortBy: RankingSort) {
	const positions = activeRankPositions(todos);
	function score(task: Todo) {
		const time = positions.time.get(task.id);
		const value = positions.value.get(task.id);
		if (time === undefined || value === undefined) return Infinity;
		return sortBy === 'time' ? time : sortBy === 'value' ? value : time + value;
	}
	return todos.toSorted(
		(a, b) =>
			Number(a.completed) - Number(b.completed) ||
			Number(a.recurring && a.occurrenceDone) - Number(b.recurring && b.occurrenceDone) ||
			Number(a.ranked) - Number(b.ranked) ||
			score(a) - score(b) ||
			0,
	);
}

export function activeRankPositions(todos: Todo[]) {
	const active = todos.filter(
		(task) =>
			!task.completed &&
			!(task.recurring && task.occurrenceDone) &&
			task.ranked &&
			task.valueRank !== null &&
			task.timeRank !== null,
	);
	return {
		value: new Map(
			active
				.toSorted((a, b) => a.valueRank! - b.valueRank!)
				.map((task, index) => [task.id, index + 1]),
		),
		time: new Map(
			active
				.toSorted((a, b) => a.timeRank! - b.timeRank!)
				.map((task, index) => [task.id, index + 1]),
		),
	};
}
