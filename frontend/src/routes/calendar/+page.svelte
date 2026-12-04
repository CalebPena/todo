<script lang="ts">
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button';
	import { Card } from '$lib/components/ui/card';
	import * as Dialog from '$lib/components/ui/dialog';
	import TaskCard from '$lib/todo/TaskCard.svelte';
	import TaskCheckbox from '$lib/todo/TaskCheckbox.svelte';
	import type { Todo } from '$lib/todo/todo';
	import * as Alert from '$lib/components/ui/alert';
	import { enhance } from '$app/forms';
	import { Bell, ChevronLeft, ChevronRight } from '@lucide/svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	type Day = PageProps['data']['days'][number];
	type CalendarTask = Day['createdTasks'][number];
	let retainedDays = $state<Record<string, Day>>({});
	let taskStates = $state<
		Record<number, { completed: boolean; recurring: boolean; occurrenceDone: boolean }>
	>({});
	let pendingId = $state<number | null>(null);
	let selectedDate = $state<string | null>(null);
	let detailsOpen = $state(false);
	function keepTasks(current: CalendarTask[], retained: CalendarTask[], scheduled = false) {
		return [
			...current,
			...retained.filter(
				(task) =>
					!current.some((item) => item.id === task.id && (!scheduled || item.at === task.at)),
			),
		];
	}
	const selectedDay = $derived.by(() => {
		const day = data.days.find((day) => day.date === selectedDate);
		if (!day) return undefined;
		const retained = retainedDays[day.date];
		if (!retained) return day;
		return {
			...day,
			createdTasks: keepTasks(day.createdTasks, retained.createdTasks),
			closedTasks: keepTasks(day.closedTasks, retained.closedTasks),
			scheduledTasks: keepTasks(day.scheduledTasks, retained.scheduledTasks, true),
		};
	});
	const sections = $derived(
		selectedDay
			? [
					{
						title: 'Created',
						tasks: selectedDay.createdTasks,
						color: 'text-red-600 dark:text-red-400',
					},
					{
						title: 'Completed',
						tasks: selectedDay.closedTasks,
						color: 'text-blue-600 dark:text-blue-400',
					},
					{
						title: 'Scheduled reminders',
						tasks: selectedDay.scheduledTasks.toSorted(
							(a, b) => Date.parse(a.at) - Date.parse(b.at),
						),
						color: 'text-purple-600 dark:text-purple-400',
					},
				]
			: [],
	);
	function taskTime(at: string) {
		return new Date(at).toLocaleTimeString(page.data.locale, {
			timeZone: page.data.timezone ?? 'UTC',
			hour: 'numeric',
			minute: '2-digit',
		});
	}
	const monthDate = $derived(new Date(`${data.month}-01T12:00:00Z`));
	const title = $derived(
		monthDate.toLocaleDateString(page.data.locale, {
			month: 'long',
			year: 'numeric',
			timeZone: 'UTC',
		}),
	);
	const today = $derived(
		new Intl.DateTimeFormat('en-CA', {
			timeZone: page.data.timezone ?? 'UTC',
			year: 'numeric',
			month: '2-digit',
			day: '2-digit',
		}).format(new Date(data.loadedAt)),
	);
	function adjacentMonth(offset: number) {
		const date = new Date(monthDate);
		date.setUTCMonth(date.getUTCMonth() + offset);
		return `/calendar?month=${date.toISOString().slice(0, 7)}`;
	}
	const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
</script>

<svelte:head><title>Calendar · Todos</title></svelte:head>

<div class="mb-5 flex flex-wrap items-center justify-between gap-3">
	<h1 class="text-xl font-semibold">{title}</h1>
	<div class="flex items-center gap-2">
		<Button href={adjacentMonth(-1)} variant="outline" size="icon" aria-label="Previous month"
			><ChevronLeft class="size-4" /></Button
		>
		<Button href="/calendar" variant="outline" size="sm">Today</Button>
		<Button href={adjacentMonth(1)} variant="outline" size="icon" aria-label="Next month"
			><ChevronRight class="size-4" /></Button
		>
	</div>
</div>
<div class="grid grid-cols-7 gap-1.5 sm:gap-3" role="table" aria-label={`${title} task calendar`}>
	<div class="contents" role="row">
		{#each weekdays as weekday (weekday)}<div
				role="columnheader"
				class="pb-2 text-center text-xs font-medium text-muted-foreground"
			>
				{weekday}
			</div>{/each}
	</div>
	{#each Array.from( { length: 6 }, (_, index) => data.days.slice(index * 7, index * 7 + 7), ) as week (week[0].date)}
		<div class="contents" role="row">
			{#each week as day (day.date)}
				{@const outside = !day.date.startsWith(data.month)}
				<Card
					role="cell"
					class={[
						'relative min-w-0 gap-0 rounded-lg p-1 shadow-none sm:rounded-xl sm:p-2',
						outside && 'bg-muted/25 opacity-45',
						day.date === today && 'border-primary/50 ring-1 ring-primary/20',
					]}
					aria-label={`${day.date}: ${day.created} created, ${day.completed} completed, net ${day.net}; ${day.reminders} scheduled reminders`}
				>
					<button
						type="button"
						aria-label={`View task details for ${day.date}`}
						aria-haspopup="dialog"
						class="absolute inset-0 z-10 cursor-pointer rounded-[inherit] hover:bg-primary/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
						onclick={() => {
							selectedDate = day.date;
							detailsOpen = true;
						}}
					></button>
					<div
						class={[
							'grid grid-cols-1 grid-rows-[36px_minmax(0,1fr)] gap-0.5 sm:grid-cols-[auto_minmax(0,1fr)] sm:grid-rows-1 sm:gap-1.5',
							day.reminders > 0 ? 'h-[74px] sm:h-12' : 'h-[98px] sm:h-[76px]',
						]}
					>
						<div
							class={[
								'flex min-h-9 min-w-3 items-center justify-center rounded-md px-0.5 text-[10px] font-medium tabular-nums sm:min-h-12 sm:min-w-9 sm:px-2 sm:text-sm',
								day.date === today
									? 'bg-primary text-primary-foreground'
									: 'bg-muted text-muted-foreground',
							]}
						>
							<time datetime={day.date} aria-current={day.date === today ? 'date' : undefined}
								>{Number(day.date.slice(-2))}</time
							>
						</div>
						<div
							title={`${day.created} created − ${day.completed} completed`}
							class={[
								'flex min-h-9 items-center justify-center rounded-md text-xs font-semibold tabular-nums sm:min-h-12 sm:text-xl',
								day.net < 0
									? 'bg-blue-100 text-blue-700 dark:bg-blue-950 dark:text-blue-300'
									: day.net > 0
										? 'bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300'
										: 'bg-muted text-muted-foreground',
							]}
						>
							{day.net > 0 ? '+' : ''}{day.net}
						</div>
					</div>
					{#if day.reminders > 0}<div
							title={`${day.reminders} scheduled reminders`}
							class="mt-1 flex h-5 items-center justify-center gap-1 rounded bg-purple-100 text-[10px] font-semibold tabular-nums text-purple-700 dark:bg-purple-950 dark:text-purple-300 sm:h-6 sm:text-xs"
						>
							<Bell class="hidden size-3 sm:block" />{day.reminders}
						</div>{/if}
				</Card>
			{/each}
		</div>
	{/each}
</div>

<Dialog.Root bind:open={detailsOpen}>
	<Dialog.Content class="max-h-[85dvh] overflow-y-auto sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title
				>{selectedDate
					? new Date(`${selectedDate}T12:00:00Z`).toLocaleDateString(page.data.locale, {
							timeZone: 'UTC',
							weekday: 'long',
							month: 'long',
							day: 'numeric',
							year: 'numeric',
						})
					: 'Day details'}</Dialog.Title
			>
			<Dialog.Description>Created, completed, and scheduled tasks for this day.</Dialog.Description>
		</Dialog.Header>
		{#if form && 'message' in form}<Alert.Root variant="destructive"
				><Alert.Description>{form.message}</Alert.Description></Alert.Root
			>{/if}
		{#each sections as section (section.title)}
			<section class="space-y-2" aria-label={section.title}>
				<h2 class={['text-sm font-semibold', section.color]}>
					{section.title} <span class="tabular-nums">({section.tasks.length})</span>
				</h2>
				{#if section.tasks.length}
					<ul class="space-y-2">
						{#each section.tasks as task, index (`${task.id}-${task.at}-${index}`)}
							{@const state = taskStates[task.id] ?? task}
							{@const checked = state.completed || (state.recurring && state.occurrenceDone)}
							<li>
								<TaskCard
									name={task.name}
									href={`/${task.id}`}
									muted={checked}
									completed={state.completed}
								>
									{#snippet actions()}
										<form
											method="POST"
											action="?/complete"
											class="relative z-10 flex shrink-0"
											use:enhance={() => {
												pendingId = task.id;
												return async ({ result, update }) => {
													try {
														if (result.type === 'success' && result.data?.task) {
															const updated = result.data.task as Todo;
															taskStates[updated.id] = updated;
															for (const day of data.days) {
																const retained = retainedDays[day.date];
																retainedDays[day.date] = {
																	...day,
																	createdTasks: keepTasks(
																		day.createdTasks,
																		retained?.createdTasks ?? [],
																	),
																	closedTasks: keepTasks(
																		day.closedTasks,
																		retained?.closedTasks ?? [],
																	),
																	scheduledTasks: keepTasks(
																		day.scheduledTasks,
																		retained?.scheduledTasks ?? [],
																		true,
																	),
																};
															}
														}
														await update({ reset: false });
													} finally {
														pendingId = null;
													}
												};
											}}
										>
											<input type="hidden" name="id" value={task.id} />
											<input type="hidden" name="completed" value={String(!checked)} />
											<Button
												type="submit"
												variant="ghost"
												class="h-auto self-stretch rounded-none px-3 hover:bg-primary/10"
												role="checkbox"
												aria-checked={checked}
												aria-label={`${checked ? 'Uncheck' : state.recurring ? 'Check off' : 'Complete'} ${task.name}`}
												disabled={pendingId !== null}
											>
												<TaskCheckbox {checked} kind={state.recurring ? 'repeat' : 'complete'} />
											</Button>
										</form>
									{/snippet}
									<p class="text-xs text-muted-foreground">
										<time datetime={task.at}>{taskTime(task.at)}</time>
									</p></TaskCard
								>
							</li>
						{/each}
					</ul>
				{:else}<p class="text-sm text-muted-foreground">None</p>{/if}
			</section>
		{/each}
	</Dialog.Content>
</Dialog.Root>
