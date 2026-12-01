<script lang="ts">
	import { afterNavigate, invalidateAll, replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button';
	import { pushRequest } from './push';

	let { taskId, recurring }: { taskId: number; recurring: boolean } = $props();
	let token = $state('');
	let busy = $state(false);
	let error = $state('');
	let message = $state('');
	afterNavigate(({ to }) => {
		const value = new URLSearchParams(to?.url.hash.slice(1)).get('notification') ?? '';
		token = /^[A-Za-z0-9_-]{43}$/.test(value) ? value : '';
		error = '';
		message = '';
	});
	async function act(action: 'snooze' | 'complete') {
		busy = true;
		error = '';
		try {
			const result = await pushRequest<{ taskId: number; recurring: boolean }>('actions', 'POST', {
				token,
				action,
			});
			if (result.taskId !== taskId)
				throw new Error('This notification belongs to a different task.');
			message =
				action === 'snooze'
					? 'Reminder snoozed.'
					: result.recurring
						? 'Checked off until the next occurrence.'
						: 'Task completed.';
			token = '';
			const url = new URL(page.url);
			url.hash = '';
			replaceState(url, page.state);
			await invalidateAll();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not apply notification action.';
		} finally {
			busy = false;
		}
	}
</script>

{#if token || message}
	<section
		aria-label="Notification actions"
		class="mb-4 flex flex-wrap items-center gap-2 rounded-lg border p-3"
	>
		{#if token}<p class="mr-auto text-sm">Task reminder</p>
			<Button disabled={busy} variant="outline" onclick={() => act('snooze')}>Snooze</Button><Button
				disabled={busy}
				onclick={() => act('complete')}>{recurring ? 'Check off' : 'Complete'}</Button
			>{/if}
		{#if message}<p role="status" class="text-sm">{message}</p>{/if}
		{#if error}<p role="alert" class="w-full text-sm text-destructive">{error}</p>{/if}
	</section>
{/if}
