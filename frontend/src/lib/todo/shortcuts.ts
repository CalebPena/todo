export const shortcuts = [
	{ key: '/', action: 'search-local', label: 'Search tasks on this page', taskPage: true },
	{ key: '?', action: 'search-global', label: 'Search all tasks', taskPage: false },
	{ key: 'h', action: 'help', label: 'Show keyboard shortcuts', taskPage: false },
	{ key: 'g', action: 'home', label: 'Go home', taskPage: false },
	{ key: 'n', action: 'create', label: 'New subtask (new task on home)', taskPage: true },
	{ key: 'm', action: 'reminders', label: 'Open current task reminders', taskPage: true },
	{ key: 'ArrowDown', action: 'focus-next', label: 'Focus next task', taskPage: true },
	{ key: 'j', action: 'focus-next', label: 'Focus next task', taskPage: true },
	{ key: 'ArrowUp', action: 'focus-previous', label: 'Focus previous task', taskPage: true },
	{ key: 'k', action: 'focus-previous', label: 'Focus previous task', taskPage: true },
	{ key: 'Enter', action: 'open-focused', label: 'Open focused task', taskPage: true },
	{
		key: 'c',
		action: 'complete-focused',
		label: 'Toggle completion of focused task',
		taskPage: true,
	},
	{ key: 'C', action: 'complete', label: 'Toggle current page task (Shift + C)', taskPage: true },
	{ key: 'e', action: 'edit', label: 'Edit current task', taskPage: true },
	{ key: '-', action: 'parent', label: 'Go to parent task', taskPage: true },
	{ key: 'r', action: 'rank-all', label: 'Rank all unranked tasks on this page', taskPage: true },
	{ key: 'R', action: 'rerank', label: 'Re-rank current task (Shift + R)', taskPage: true },
] as const;

export type ShortcutAction = (typeof shortcuts)[number]['action'];
const shortcutEvent = 'todo:shortcut';

export function dispatchShortcut(action: ShortcutAction) {
	window.dispatchEvent(new CustomEvent<ShortcutAction>(shortcutEvent, { detail: action }));
}

export function listenForShortcuts(handler: (action: ShortcutAction) => void) {
	const listener = (event: Event) => handler((event as CustomEvent<ShortcutAction>).detail);
	window.addEventListener(shortcutEvent, listener);
	return () => window.removeEventListener(shortcutEvent, listener);
}
