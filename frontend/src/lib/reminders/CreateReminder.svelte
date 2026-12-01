<script lang="ts">
	import { onMount } from 'svelte';
	import { Bell, X } from '@lucide/svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import ReminderDatePicker from './ReminderDatePicker.svelte';
	import RepeatSettings from './RepeatSettings.svelte';
	import { reminderRequest } from './api';
	import { applyQuickset, type Quickset } from './quickset';
	import { localDate, type ReminderDraft } from './reminder';

	const id = $props.id();
	let reminder = $state<ReminderDraft | null>(null);
	let quicksets = $state<Quickset[]>([]);
	let error = $state('');
	let quicksetError = $state('');
	let today = $state('');
	async function loadQuicksets() {
		quicksetError = '';
		try {
			quicksets = (await reminderRequest<{ items: Quickset[] }>('quicksets')).items;
		} catch {
			quicksetError = 'Could not load quicksets. You can still enter a reminder below.';
		}
	}
	onMount(() => {
		void loadQuicksets();
	});
	function add() {
		const now = new Date();
		const next = new Date(now.getTime() + 60 * 60 * 1000);
		today = localDate(now);
		reminder = {
			id: crypto.randomUUID(),
			date: today,
			time: `${String(next.getHours()).padStart(2, '0')}:${String(next.getMinutes()).padStart(2, '0')}`,
			timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
			repeat: 'none',
			interval: 1,
			unit: 'days',
			weekdays: [now.getDay()],
		};
		error = '';
	}
	function apply(quickset: Quickset) {
		try {
			reminder = applyQuickset(quickset);
			error = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not apply quickset.';
		}
	}
</script>

{#if reminder}
	<section aria-label="New todo reminder" class="mt-2 space-y-4 border-t pt-4">
		<div class="flex items-center justify-between gap-2">
			<h2 class="flex items-center gap-2 text-sm font-medium"><Bell class="size-4" />Reminder</h2>
			<Button
				type="button"
				variant="ghost"
				size="icon"
				aria-label="Remove reminder"
				onclick={() => {
					reminder = null;
					error = '';
				}}><X class="size-4" /></Button
			>
		</div>
		{#if quicksets.length}
			<div class="flex flex-wrap gap-2" aria-label="Reminder quicksets">
				{#each quicksets as quickset (quickset.id)}<Button
						type="button"
						variant="outline"
						onclick={() => apply(quickset)}>{quickset.name}</Button
					>{/each}
			</div>
		{/if}
		{#if quicksetError}<p role="status" class="text-xs text-muted-foreground">{quicksetError}</p>
			<Button type="button" variant="outline" onclick={loadQuicksets}>Retry quicksets</Button>{/if}
		<div class="grid grid-cols-2 gap-3">
			<div class="min-w-0 space-y-2">
				<Label for={`${id}-date`}>Date</Label><ReminderDatePicker
					id={`${id}-date`}
					bind:value={reminder.date}
					min={today}
					onchange={() => {
						if (reminder?.date) reminder.weekdays = [new Date(`${reminder.date}T12:00`).getDay()];
					}}
				/>
			</div>
			<div class="min-w-0 space-y-2">
				<Label for={`${id}-time`}>Time</Label><Input
					id={`${id}-time`}
					type="time"
					class="appearance-none bg-background [&::-webkit-calendar-picker-indicator]:hidden"
					bind:value={reminder.time}
					required
				/>
			</div>
		</div>
		<RepeatSettings
			bind:repeat={reminder.repeat}
			bind:interval={reminder.interval}
			bind:unit={reminder.unit}
			bind:selectedDays={reminder.weekdays}
			date={reminder.date}
		/>
		{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
		<input type="hidden" name="reminder" value={JSON.stringify(reminder)} />
	</section>
{:else}
	<div>
		<Button type="button" variant="outline" onclick={add}
			><Bell class="size-4" />Add reminder</Button
		>
	</div>
{/if}
