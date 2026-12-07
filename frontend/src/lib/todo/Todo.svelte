<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import TaskCard from './TaskCard.svelte';
	import { getContext, onMount, type Snippet } from 'svelte';
	import { listenForShortcuts } from './shortcuts';
	import { flip } from 'svelte/animate';
	import { cubicOut } from 'svelte/easing';
	import { prefersReducedMotion } from 'svelte/motion';
	import type { Todo } from './todo';
	import CompleteButton from './CompleteButton.svelte';
	import TodoDescription from './TodoDescription.svelte';
	import RankingGraph from './RankingGraph.svelte';
	import ReminderBadge from './ReminderBadge.svelte';
	import {
		activeRankPositions,
		sortTasks,
		rankingSortContext,
		type RankingSort,
		type RankingSortState,
	} from './ranking';

	let {
		todo,
		todos,
		controls,
		forms,
	}: { todo: Todo | null; todos: Todo[]; controls: Snippet; forms: Snippet } = $props();

	let hoveredId = $state<number | null>(null);
	let taskList = $state<HTMLOListElement>();
	function focusedRow() {
		const element = document.activeElement;
		const row =
			element instanceof Element ? element.closest<HTMLElement>('[data-task-list-item]') : null;
		return row && taskList?.contains(row) ? row : null;
	}
	onMount(() =>
		listenForShortcuts((action) => {
			if (action === 'focus-next' || action === 'focus-previous') {
				const rows = Array.from(
					taskList?.querySelectorAll<HTMLElement>('[data-task-list-item]') ?? [],
				);
				if (!rows.length) return;
				const current = focusedRow();
				const index = current ? rows.indexOf(current) : -1;
				const nextIndex =
					index < 0
						? action === 'focus-next'
							? 0
							: rows.length - 1
						: Math.max(0, Math.min(rows.length - 1, index + (action === 'focus-next' ? 1 : -1)));
				rows[nextIndex].focus({ preventScroll: true });
				rows[nextIndex].scrollIntoView({ block: 'nearest' });
			} else if (action === 'complete-focused') {
				focusedRow()?.querySelector<HTMLButtonElement>('button[role="checkbox"]')?.click();
			} else if (action === 'open-focused') {
				const taskId = focusedRow()?.dataset.taskListItem;
				if (taskId) void goto(`/${taskId}`);
			}
		}),
	);
	afterNavigate(() => {
		hoveredId = null;
	});
	let unranked = $derived(
		todos.filter((task) => !task.completed && !task.ranked).toSorted((a, b) => a.id - b.id),
	);
	const rankingSort = getContext<RankingSortState>(rankingSortContext);
	const sortOptions: { value: RankingSort; label: string }[] = [
		{ value: 'mix', label: 'Mix' },
		{ value: 'value', label: 'Value' },
		{ value: 'time', label: 'Time' },
	];
	const positions = $derived(activeRankPositions(todos));
	let sortedTodos = $derived(sortTasks(todos, rankingSort.sortBy));
</script>

<div class="mb-4 flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-start sm:justify-between">
	<div class="w-full sm:order-2 sm:w-auto">{@render controls()}</div>
	<h1
		class={[
			'min-w-0 break-words text-3xl font-semibold tracking-tight text-primary',
			todo?.completed && 'line-through',
		]}
	>
		{todo?.name ?? 'Todos'}
	</h1>
</div>
{#if todo}
	<TodoDescription descrption={todo.description} />
	{#if todo.completed}<Badge variant="secondary" class="mt-2">Completed</Badge>{/if}
	{#if todo.hasReminder}<ReminderBadge {todo} class="mt-2" />{/if}
{/if}

{@render forms()}

<RankingGraph {todos} {hoveredId} />

<div class="mt-6 mb-4 flex flex-wrap items-center justify-between gap-3">
	<h2 class="text-xl font-semibold text-primary">{todo ? 'Subtasks:' : 'Tasks:'}</h2>
	<div class="flex flex-wrap items-center gap-2">
		{#if unranked.length > 0}
			<Button variant="outline" size="sm" href={`/${unranked[0].id}/rank?all=true`}
				>Rank all ({unranked.length})</Button
			>
		{/if}
		<div
			role="group"
			aria-label="Sort tasks by ranking"
			class="inline-flex items-center rounded-lg bg-muted p-1 text-muted-foreground"
		>
			{#each sortOptions as option (option.value)}
				<Button
					variant="ghost"
					size="sm"
					class={[
						'h-7 rounded-md px-3 hover:text-foreground',
						rankingSort.sortBy === option.value
							? 'bg-background text-foreground shadow-sm hover:bg-background dark:bg-input/30 dark:hover:bg-input/30'
							: 'hover:bg-transparent dark:hover:bg-transparent',
					]}
					aria-pressed={rankingSort.sortBy === option.value}
					onclick={() => {
						rankingSort.sortBy = option.value;
					}}>{option.label}</Button
				>
			{/each}
		</div>
	</div>
</div>
{#if todos.length > 0}
	<ol bind:this={taskList} class="flex list-none flex-col gap-4 p-0">
		{#each sortedTodos as child (child.id)}
			<li
				data-task-list-item={child.id}
				tabindex="-1"
				class="rounded-lg focus:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 focus-visible:ring-offset-background"
				animate:flip={{ duration: prefersReducedMotion.current ? 0 : 650, easing: cubicOut }}
				onpointerenter={() => (hoveredId = child.id)}
				onpointerleave={() => (hoveredId = null)}
			>
				<TaskCard
					name={child.name}
					href={`/${child.id}`}
					muted={child.completed || (child.recurring && child.occurrenceDone)}
					completed={child.completed}
				>
					{#snippet actions()}
						<div class="flex w-12 shrink-0 items-stretch border-r border-border">
							<CompleteButton todo={child} iconOnly />
						</div>
					{/snippet}
					{#snippet badges()}
						{#if child.completed}<Badge variant="secondary">Completed</Badge>{/if}
						{#if child.hasReminder}<ReminderBadge todo={child} />{/if}
					{/snippet}
					<TodoDescription descrption={child.description} lineClamp={2} />
					{#snippet trailing()}
						{#if !child.completed && !child.ranked}
							<div class="flex shrink-0 items-center border-l px-3 sm:w-40 sm:justify-center">
								<Button
									variant="outline"
									href={`/${child.id}/rank`}
									aria-label={`Rank ${child.name}`}>Rank task</Button
								>
							</div>
						{:else if child.ranked && !(child.recurring && child.occurrenceDone)}
							<a
								href={`/${child.id}/rank`}
								aria-label={`Re-rank ${child.name}`}
								title="Re-rank task"
								class="shrink-0 rounded-r-lg transition-opacity hover:opacity-80 focus-visible:outline-2 focus-visible:outline-ring"
							>
								<dl class="grid h-full shrink-0 grid-cols-1 border-l text-center sm:grid-cols-2">
									<div
										class="flex min-w-16 flex-col justify-center gap-1 bg-rose-50 px-3 py-3 text-rose-700 dark:bg-rose-950 dark:text-rose-300 sm:min-w-20"
										title="Value rank among siblings. 1 is most valuable."
									>
										<dt class="text-[10px] font-semibold tracking-wider uppercase">Value</dt>
										<dd class="text-2xl leading-none font-bold tabular-nums">
											#{positions.value.get(child.id)}
										</dd>
									</div>
									<div
										class="flex min-w-16 flex-col justify-center gap-1 border-t bg-blue-50 px-3 py-3 text-blue-700 dark:bg-blue-950 dark:text-blue-300 sm:min-w-20 sm:border-t-0 sm:border-l"
										title="Time rank among siblings. 1 takes the least time."
									>
										<dt class="text-[10px] font-semibold tracking-wider uppercase">Time</dt>
										<dd class="text-2xl leading-none font-bold tabular-nums">
											#{positions.time.get(child.id)}
										</dd>
									</div>
								</dl>
							</a>
						{/if}
					{/snippet}
				</TaskCard>
			</li>
		{/each}
	</ol>
{:else}
	<p class="text-sm text-muted-foreground">No {todo ? 'subtasks' : 'todos'} yet.</p>
{/if}
