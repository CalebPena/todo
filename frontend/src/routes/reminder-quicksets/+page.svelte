<script lang="ts">
	import { onMount } from 'svelte';
	import { Pencil, Plus, Trash2 } from '@lucide/svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import ReminderSelect from '$lib/reminders/ReminderSelect.svelte';
	import RepeatSettings from '$lib/reminders/RepeatSettings.svelte';
	import { reminderRequest } from '$lib/reminders/api';
	import {
		applyQuickset,
		newQuickset,
		timeUnits,
		type Adjustment,
		type Quickset,
	} from '$lib/reminders/quickset';
	import { describeReminder } from '$lib/reminders/reminder';
	import PushSettings from '$lib/pwa/PushSettings.svelte';

	let quicksets = $state<Quickset[]>([]);
	let defaultQuicksetId = $state('standard');
	let savedDefaultId = $state<string | null>(null);
	const defaultOptions = $derived([
		{ value: 'standard', label: 'Standard timing (today, one hour ahead)' },
		...quicksets.map((item) => ({ value: item.id, label: item.name })),
	]);
	let draft = $state<Quickset | null>(null);
	let editing = $state(false);
	let loading = $state(true);
	let saving = $state(false);
	let error = $state('');
	let previewAt = $state<number | null>(null);
	const preview = $derived.by(() => {
		if (!draft || previewAt === null) return '';
		try {
			const description = describeReminder(applyQuickset(draft, new Date(previewAt)));
			return `${description.when} · ${description.recurrence}`;
		} catch (err) {
			return err instanceof Error ? err.message : 'Could not preview quickset.';
		}
	});
	const modes: { value: Adjustment['mode']; label: string }[] = [
		{ value: 'keep', label: 'Keep' },
		{ value: 'offset', label: 'Offset by' },
		{ value: 'set', label: 'Set to' },
	];
	async function load() {
		loading = true;
		error = '';
		try {
			const configuration = await reminderRequest<{
				items: Quickset[];
				defaultQuicksetId: string | null;
			}>('quicksets');
			quicksets = configuration.items;
			defaultQuicksetId = configuration.defaultQuicksetId ?? 'standard';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not load quicksets.';
		} finally {
			loading = false;
		}
	}
	onMount(() => {
		void load();
	});
	function start(quickset?: Quickset) {
		draft = quickset ? structuredClone($state.snapshot(quickset)) : newQuickset();
		editing = !!quickset;
		error = '';
		previewAt = null;
	}
	function cancel() {
		draft = null;
		error = '';
		previewAt = null;
	}
	function showPreview() {
		previewAt = Date.now();
	}
	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!draft || saving) return;
		saving = true;
		error = '';
		try {
			const { item } = await reminderRequest<{ item: Quickset }>(
				`quicksets${editing ? `/${draft.id}` : ''}`,
				editing ? 'PUT' : 'POST',
				{ ...draft, name: draft.name.trim() },
			);
			quicksets = editing
				? quicksets.map((old) => (old.id === item.id ? item : old))
				: [...quicksets, item];
			cancel();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not save quickset.';
		} finally {
			saving = false;
		}
	}
	async function remove(quickset: Quickset) {
		saving = true;
		error = '';
		try {
			await reminderRequest(`quicksets/${quickset.id}`, 'DELETE');
			quicksets = quicksets.filter((item) => item.id !== quickset.id);
			if (defaultQuicksetId === quickset.id) {
				defaultQuicksetId = 'standard';
				savedDefaultId = null;
			}
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not remove quickset.';
		} finally {
			saving = false;
		}
	}
	async function saveDefault(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		error = '';
		savedDefaultId = null;
		const selected = defaultQuicksetId;
		try {
			await reminderRequest('quicksets/default', 'PUT', {
				quicksetId: selected === 'standard' ? null : selected,
			});
			savedDefaultId = selected;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not save default reminder.';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Reminder settings · Todos</title></svelte:head>
<div class="mx-auto max-w-lg space-y-6">
	<div class="space-y-2">
		<h1 class="text-xl font-semibold">Reminder settings</h1>
		<p class="text-sm text-muted-foreground">
			Choose what each button does. Offsets start from the current date and time.
		</p>
	</div>
	<PushSettings />
	<h2 class="text-sm font-semibold">Quicksets</h2>
	{#if loading}<p role="status" class="text-sm text-muted-foreground">Loading quicksets…</p>
	{:else if draft}
		<form onsubmit={save}>
			<fieldset disabled={saving} class="space-y-5">
				<h2 class="text-sm font-semibold">{editing ? 'Edit quickset' : 'New quickset'}</h2>
				<div class="space-y-2">
					<Label for="quickset-name">Name</Label><Input
						id="quickset-name"
						bind:value={draft.name}
						maxlength={100}
						required
						placeholder="Tomorrow morning"
					/>
				</div>
				<div class="space-y-3">
					{#each timeUnits as unit (unit.key)}
						<div class="grid grid-cols-[4rem_minmax(0,1fr)_5.5rem] items-center gap-3">
							<Label for={`quickset-${unit.key}-mode`}>{unit.label}</Label>
							<ReminderSelect
								id={`quickset-${unit.key}-mode`}
								bind:value={draft[unit.key].mode}
								options={modes}
							/>
							{#if draft[unit.key].mode !== 'keep'}
								<Input
									aria-label={`${unit.label} ${draft[unit.key].mode === 'set' ? 'value' : 'offset'}`}
									type="number"
									step={1}
									min={draft[unit.key].mode === 'set' ? unit.min : -10000}
									max={draft[unit.key].mode === 'set' ? unit.max : 10000}
									required
									bind:value={draft[unit.key].value}
								/>
							{/if}
						</div>
					{/each}
				</div>
				<p class="text-xs text-muted-foreground">
					Applied in order: year → month → day → hour → minute. Month is 1–12. Hour is 0–23. Month
					and year offsets clamp to the last valid day.
				</p>
				<RepeatSettings
					bind:repeat={draft.repeat}
					bind:interval={draft.interval}
					bind:unit={draft.unit}
					bind:selectedDays={draft.weekdays}
				/>
				<div class="space-y-2">
					<Button type="button" variant="outline" onclick={showPreview}>Preview from now</Button
					>{#if preview}<p role="status" class="text-sm">{preview}</p>{/if}
				</div>
				{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
				<div class="flex justify-end gap-2">
					<Button type="button" variant="ghost" onclick={cancel}>Cancel</Button><Button
						type="submit">{saving ? 'Saving…' : 'Save quickset'}</Button
					>
				</div>
			</fieldset>
		</form>
	{:else}
		{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>
			<Button variant="outline" onclick={load}>Reload</Button>{/if}
		{#if quicksets.length}
			<div class="divide-y">
				{#each quicksets as quickset (quickset.id)}
					<div class="flex items-center gap-2 py-3">
						<div class="min-w-0 flex-1">
							<p class="break-words text-sm font-medium">{quickset.name}</p>
							<p class="text-xs text-muted-foreground">
								{timeUnits
									.filter((unit) => quickset[unit.key].mode !== 'keep')
									.map(
										(unit) =>
											`${unit.label} ${quickset[unit.key].mode === 'set' ? '= ' : quickset[unit.key].value >= 0 ? '+' : ''}${quickset[unit.key].value}`,
									)
									.join(' · ') || 'Keep current date and time'}
							</p>
							<p class="text-xs text-muted-foreground">
								{quickset.repeat === 'custom'
									? `Every ${quickset.interval} ${quickset.unit}`
									: quickset.repeat === 'none'
										? 'Does not repeat'
										: quickset.repeat}
							</p>
						</div>
						<Button
							variant="ghost"
							size="icon"
							disabled={saving}
							aria-label={`Edit ${quickset.name}`}
							onclick={() => start(quickset)}><Pencil class="size-4" /></Button
						>
						<Button
							variant="ghost"
							size="icon"
							disabled={saving}
							aria-label={`Remove ${quickset.name}`}
							onclick={() => remove(quickset)}><Trash2 class="size-4" /></Button
						>
					</div>
				{/each}
			</div>
		{:else if !error}<p class="py-6 text-center text-sm text-muted-foreground">
				No quicksets configured.
			</p>{/if}
		<Button disabled={saving} onclick={() => start()}><Plus class="size-4" />Add quickset</Button>
	{/if}
	{#if !loading}
		<form onsubmit={saveDefault} class="space-y-3 border-t pt-6">
			<div class="space-y-2">
				<Label for="default-reminder">Default reminder preset</Label><ReminderSelect
					id="default-reminder"
					bind:value={defaultQuicksetId}
					options={defaultOptions}
				/>
			</div>
			<p class="text-xs text-muted-foreground">
				Applied automatically when you add a reminder, including during task creation. Editing
				existing reminders does not change them.
			</p>
			<Button type="submit" disabled={saving}>Save default</Button>
			{#if savedDefaultId === defaultQuicksetId}<p
					role="status"
					class="text-sm text-muted-foreground"
				>
					Default reminder saved.
				</p>{/if}
		</form>
	{/if}
</div>
