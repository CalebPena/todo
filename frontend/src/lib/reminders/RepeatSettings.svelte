<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import ReminderSelect from './ReminderSelect.svelte';
	import { weekdays, type Repeat, type RepeatUnit } from './reminder';

	let {
		repeat = $bindable<Repeat>('none'),
		interval = $bindable(1),
		unit = $bindable<RepeatUnit>('days'),
		selectedDays = $bindable<number[]>([]),
		date = '',
	}: {
		repeat?: Repeat;
		interval?: number;
		unit?: RepeatUnit;
		selectedDays?: number[];
		date?: string;
	} = $props();
	const id = $props.id();
	const repeatOptions: { value: Repeat; label: string }[] = [
		{ value: 'none', label: 'Does not repeat' },
		{ value: 'daily', label: 'Daily' },
		{ value: 'weekly', label: 'Weekly' },
		{ value: 'monthly', label: 'Monthly' },
		{ value: 'yearly', label: 'Yearly' },
		{ value: 'custom', label: 'Custom…' },
	];
	const unitOptions: { value: RepeatUnit; label: string }[] = [
		{ value: 'days', label: 'days' },
		{ value: 'weeks', label: 'weeks' },
		{ value: 'months', label: 'months' },
		{ value: 'years', label: 'years' },
	];
</script>

<div class="space-y-2">
	<Label for={`${id}-repeat`}>Repeat</Label>
	<ReminderSelect id={`${id}-repeat`} bind:value={repeat} options={repeatOptions} />
</div>
{#if repeat === 'custom'}
	<div class="flex items-center gap-3">
		<Label for={`${id}-interval`} class="shrink-0">Every</Label>
		<Input
			id={`${id}-interval`}
			type="number"
			min={1}
			max={10000}
			step={1}
			required
			bind:value={interval}
			class="w-20"
		/>
		<div class="min-w-0 flex-1">
			<ReminderSelect
				id={`${id}-unit`}
				label="Repeat interval unit"
				bind:value={unit}
				options={unitOptions}
			/>
		</div>
	</div>
{/if}
{#if repeat === 'weekly' || (repeat === 'custom' && unit === 'weeks')}
	<fieldset class="space-y-2">
		<legend class="mb-2 text-sm font-medium">Repeat on</legend>
		<div class="flex justify-between gap-1">
			{#each weekdays as day (day.value)}
				<Button
					type="button"
					variant={selectedDays.includes(day.value) ? 'default' : 'outline'}
					size="icon"
					class="size-9 rounded-full"
					aria-label={day.label}
					aria-pressed={selectedDays.includes(day.value)}
					onclick={() =>
						(selectedDays = selectedDays.includes(day.value)
							? selectedDays.filter((value) => value !== day.value)
							: [...selectedDays, day.value])}>{day.short}</Button
				>
			{/each}
		</div>
	</fieldset>
{/if}
{#if date && (repeat === 'monthly' || (repeat === 'custom' && unit === 'months'))}
	<p class="text-xs text-muted-foreground">
		On day {Number(date.slice(-2))} of the month. Months without this day are skipped.
	</p>
{/if}
