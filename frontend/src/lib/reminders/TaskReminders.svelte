<script lang="ts">
	import { onMount } from 'svelte';
	import { Bell, Pencil, Plus, Trash2 } from '@lucide/svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Dialog from '$lib/components/ui/dialog';
	import type { Todo } from '$lib/todo/todo';
	import ReminderDatePicker from './ReminderDatePicker.svelte';
	import RepeatSettings from './RepeatSettings.svelte';
	import { reminderRequest } from './api';
	import { applyQuickset, type Quickset } from './quickset';
	import {
		describeReminder,
		localDate,
		type ReminderDraft,
		type Repeat,
		type RepeatUnit,
	} from './reminder';

	let { todo }: { todo: Todo } = $props();
	const id = $props.id();
	let open = $state(false);
	let showForm = $state(false);
	let reminders = $state<ReminderDraft[]>([]);
	let quicksets = $state<Quickset[]>([]);
	let editingId = $state<string | null>(null);
	let date = $state('');
	let time = $state('');
	let today = $state('');
	let timezone = $state('');
	let repeat = $state<Repeat>('none');
	let interval = $state(1);
	let unit = $state<RepeatUnit>('days');
	let selectedDays = $state<number[]>([]);
	let error = $state('');
	let loadError = $state('');
	let loading = $state(true);
	let saving = $state(false);
	let loadVersion = 0;
	const path = $derived(`tasks/${todo.id}`);

	async function load() {
		const version = ++loadVersion;
		loading = true;
		loadError = '';
		try {
			const [saved, presets] = await Promise.all([
				reminderRequest<{ items: ReminderDraft[] }>(path),
				reminderRequest<{ items: Quickset[] }>('quicksets'),
			]);
			if (version !== loadVersion) return;
			reminders = saved.items;
			quicksets = presets.items;
		} catch (err) {
			if (version === loadVersion)
				loadError = err instanceof Error ? err.message : 'Could not load reminders.';
		} finally {
			if (version === loadVersion) loading = false;
		}
	}
	onMount(() => {
		void load();
	});

	function reset() {
		const now = new Date();
		const next = new Date(now.getTime() + 60 * 60 * 1000);
		today = localDate(now);
		date = today;
		time = `${String(next.getHours()).padStart(2, '0')}:${String(next.getMinutes()).padStart(2, '0')}`;
		timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
		repeat = 'none';
		interval = 1;
		unit = 'days';
		selectedDays = [now.getDay()];
		error = '';
		editingId = null;
	}
	function fill(reminder: ReminderDraft) {
		date = reminder.date;
		time = reminder.time;
		timezone = reminder.timezone;
		repeat = reminder.repeat;
		interval = reminder.interval;
		unit = reminder.unit;
		selectedDays = [...reminder.weekdays];
		error = '';
	}
	function edit(reminder: ReminderDraft) {
		reset();
		fill(reminder);
		editingId = reminder.id;
		showForm = true;
	}
	function apply(quickset: Quickset) {
		try {
			fill(applyQuickset(quickset));
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not apply quickset.';
		}
	}
	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (saving) return;
		error = '';
		if (!date || !time) {
			error = 'Choose a date and time.';
			return;
		}
		if (repeat === 'none' && new Date(`${date}T${time}`).getTime() <= Date.now()) {
			error = 'Choose a date and time in the future.';
			return;
		}
		saving = true;
		const existingId = editingId;
		const reminder: ReminderDraft = {
			id: editingId ?? crypto.randomUUID(),
			date,
			time,
			timezone,
			repeat,
			interval,
			unit,
			weekdays: [...selectedDays],
		};
		try {
			const { item } = await reminderRequest<{ item: ReminderDraft }>(
				`${path}${existingId ? `/${existingId}` : ''}`,
				existingId ? 'PUT' : 'POST',
				reminder,
			);
			reminders = existingId
				? reminders.map((old) => (old.id === existingId ? item : old))
				: [...reminders, item];
			reset();
			showForm = false;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not save reminder.';
		} finally {
			saving = false;
		}
	}
	async function remove(reminder: ReminderDraft) {
		saving = true;
		error = '';
		try {
			await reminderRequest(`${path}/${reminder.id}`, 'DELETE');
			reminders = reminders.filter((item) => item.id !== reminder.id);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not remove reminder.';
		} finally {
			saving = false;
		}
	}
</script>

<Dialog.Root
	bind:open
	onOpenChange={(value) => {
		if (value) {
			reset();
			showForm = false;
			if (!saving) void load();
		}
	}}
>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="outline"
				size="icon"
				aria-label={`Reminders for ${todo.name}${reminders.length ? `, ${reminders.length} reminders` : ''}`}
				title="Reminders"
				class={reminders.length
					? 'border-purple-600 bg-purple-600 text-white hover:bg-purple-700 hover:text-white dark:border-purple-600 dark:bg-purple-600 dark:hover:bg-purple-700'
					: 'text-muted-foreground hover:text-purple-600'}
			>
				<Bell class="size-4" fill={reminders.length ? 'currentColor' : 'none'} />
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content
		class="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
		onInteractOutside={(event) => {
			if (saving) event.preventDefault();
		}}
		onEscapeKeydown={(event) => {
			if (saving) event.preventDefault();
		}}
	>
		<Dialog.Header>
			<Dialog.Title>Reminders</Dialog.Title>
			<Dialog.Description class="break-words">{todo.name}</Dialog.Description>
		</Dialog.Header>
		{#if !showForm}
			{#if loading}
				<p class="py-6 text-center text-sm text-muted-foreground" role="status">
					Loading reminders…
				</p>
			{:else if loadError}
				<p role="alert" class="text-sm text-destructive">{loadError}</p>
				<Button variant="outline" onclick={load}>Try again</Button>
			{:else}
				{#if reminders.length}
					<section aria-label="Reminders" class="space-y-1 border-b pb-4">
						{#each reminders as reminder (reminder.id)}
							{@const description = describeReminder(reminder)}
							<div class="flex items-center gap-2 rounded-md py-2">
								<Bell class="size-4 shrink-0 text-primary" />
								<div class="min-w-0 flex-1">
									<p class="text-sm font-medium">{description.when}</p>
									<p class="text-xs text-muted-foreground">{description.recurrence}</p>
								</div>
								<Button
									variant="ghost"
									size="icon"
									disabled={saving}
									aria-label={`Edit reminder ${description.when}`}
									onclick={() => edit(reminder)}><Pencil class="size-4" /></Button
								>
								<Button
									variant="ghost"
									size="icon"
									disabled={saving}
									aria-label={`Remove reminder ${description.when}`}
									onclick={() => remove(reminder)}><Trash2 class="size-4" /></Button
								>
							</div>
						{/each}
					</section>
				{:else}<p class="py-6 text-center text-sm text-muted-foreground">No reminders set.</p>{/if}
				{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
				<Button
					disabled={saving}
					onclick={() => {
						reset();
						showForm = true;
					}}><Plus class="size-4" />Add reminder</Button
				>
			{/if}
		{:else}
			<form onsubmit={save}>
				<fieldset disabled={saving} class="space-y-4">
					{#if quicksets.length}
						<div class="flex flex-wrap gap-2" aria-label="Reminder quicksets">
							{#each quicksets as quickset (quickset.id)}<Button
									type="button"
									variant="outline"
									onclick={() => apply(quickset)}>{quickset.name}</Button
								>{/each}
						</div>
					{/if}
					<div class="grid grid-cols-2 gap-3">
						<div class="min-w-0 space-y-2">
							<Label for={`${id}-date`}>Date</Label><ReminderDatePicker
								id={`${id}-date`}
								bind:value={date}
								min={editingId ? undefined : today}
								onchange={() => {
									if (date) selectedDays = [new Date(`${date}T12:00`).getDay()];
								}}
							/>
						</div>
						<div class="min-w-0 space-y-2">
							<Label for={`${id}-time`}>Time</Label><Input
								id={`${id}-time`}
								type="time"
								class="appearance-none bg-background [&::-webkit-calendar-picker-indicator]:hidden"
								bind:value={time}
								required
							/>
						</div>
					</div>
					<RepeatSettings bind:repeat bind:interval bind:unit bind:selectedDays {date} />
					{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
					<div class="flex flex-wrap justify-end gap-2 pt-2">
						<Button
							type="button"
							variant="ghost"
							onclick={() => {
								reset();
								showForm = false;
							}}>Cancel</Button
						>
						<Button type="submit"
							>{#if editingId}<Pencil class="size-4" />{:else}<Plus class="size-4" />{/if}{saving
								? 'Saving…'
								: editingId
									? 'Update reminder'
									: 'Add reminder'}</Button
						>
					</div>
				</fieldset>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
