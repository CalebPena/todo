<script lang="ts">
	import { onMount } from 'svelte';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { disablePush, enablePush, pushRequest, supportsPush } from './push';

	let supported = $state(false);
	let enabled = $state(false);
	let busy = $state(false);
	let loaded = $state(false);
	let snoozeMinutes = $state(10);
	let error = $state('');
	let saved = $state(false);
	async function load() {
		error = '';
		try {
			const settings = await pushRequest<{ snoozeMinutes: number }>('settings');
			snoozeMinutes = settings.snoozeMinutes;
			loaded = true;
			if (supported) {
				const registration = await navigator.serviceWorker.getRegistration('/');
				enabled = !!(await registration?.pushManager.getSubscription());
			}
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not load notification settings.';
		}
	}
	onMount(() => {
		supported = supportsPush();
		void load();
	});
	async function toggle() {
		busy = true;
		error = '';
		try {
			if (enabled) await disablePush();
			else await enablePush();
			enabled = !enabled;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not change notifications.';
		} finally {
			busy = false;
		}
	}
	async function save(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		saved = false;
		try {
			await pushRequest('settings', 'PUT', { snoozeMinutes });
			saved = true;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not save snooze settings.';
		} finally {
			busy = false;
		}
	}
</script>

<section aria-label="Push notifications" class="space-y-4 border-b pb-6">
	<div class="space-y-2">
		<h2 class="text-sm font-semibold">Push notifications</h2>
		<p class="text-sm text-muted-foreground">
			Tap a reminder to open its task. Snooze or complete it from the notification when your device
			supports action buttons.
		</p>
	</div>
	<Button type="button" variant="outline" disabled={busy || !supported} onclick={toggle}
		>{busy
			? 'Updating…'
			: enabled
				? 'Disable notifications on this device'
				: 'Enable notifications on this device'}</Button
	>
	{#if !supported}<p class="text-xs text-muted-foreground">
			On iPhone, add Todos to your Home Screen, then enable notifications from the installed app.
		</p>{/if}
	<form onsubmit={save} class="flex flex-wrap items-end gap-3">
		<div class="space-y-2">
			<Label for="snooze-minutes">Snooze duration (minutes)</Label><Input
				id="snooze-minutes"
				class="w-32"
				type="number"
				min={1}
				max={10080}
				step={1}
				required
				disabled={busy || !loaded}
				bind:value={snoozeMinutes}
				oninput={() => (saved = false)}
			/>
		</div>
		<Button type="submit" disabled={busy || !loaded}>Save snooze</Button>
	</form>
	{#if saved}<p role="status" class="text-sm text-muted-foreground">Snooze duration saved.</p>{/if}
	{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>
		{#if !loaded}<Button variant="outline" onclick={load}>Try again</Button>{/if}{/if}
</section>
