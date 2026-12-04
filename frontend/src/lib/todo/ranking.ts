import type { Todo } from './todo';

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
