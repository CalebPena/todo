<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button } from '$lib/components/ui/button';
	import TaskCard from '$lib/todo/TaskCard.svelte';
	import { flip } from 'svelte/animate';
	import { cubicOut } from 'svelte/easing';
	import { prefersReducedMotion } from 'svelte/motion';
	import * as Alert from '$lib/components/ui/alert';
	import TodoDescription from '$lib/todo/TodoDescription.svelte';
	import TaskCheckbox from '$lib/todo/TaskCheckbox.svelte';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	let pendingId = $state<string | null>(null);
	let pendingAction = $state('');
	type Notification = PageProps['data']['notifications'][number];
	type NotificationRow = Notification & { undoEventId?: string; undoToken?: string };
	let completed = $state<NotificationRow[]>([]);
	const notifications = $derived.by(() => {
		const rows = new Map<number, NotificationRow>(
			completed.map((item) => [item.taskId, item]),
		);
		data.notifications.forEach((item) => rows.set(item.taskId, item));
		return [...rows.values()].sort(
			(a, b) => Date.parse(a.receivedAt) - Date.parse(b.receivedAt) || a.id.localeCompare(b.id),
		);
	});
	function receivedAt(value: string) {
		return new Intl.DateTimeFormat(data.locale, {
			timeZone: data.timezone ?? 'UTC',
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
		}).format(new Date(value));
	}
</script>

<svelte:head><title>Notifications · Todos</title></svelte:head>
<div class="mb-6 flex flex-wrap items-center justify-between gap-3">
	<div class="space-y-1">
		<h1 class="text-3xl font-semibold tracking-tight text-primary">Notifications</h1>
		<p class="text-sm text-muted-foreground">Outstanding reminders, oldest first.</p>
	</div>
</div>
{#if form && 'message' in form}<Alert.Root variant="destructive" class="mb-4"
		><Alert.Description>{form.message}</Alert.Description></Alert.Root
	>{/if}
{#if notifications.length}
	<ol class="flex list-none flex-col gap-4 p-0">
		{#each notifications as notification (notification.id)}
			<li animate:flip={{ duration: prefersReducedMotion.current ? 0 : 650, easing: cubicOut }}>
				<TaskCard
					name={notification.name}
					href={`/${notification.taskId}`}
					muted={!!notification.undoToken}
					completed={!!notification.undoToken && !notification.recurring}
				>
					{#snippet actions()}
						<form
							id={`notification-${notification.id}`}
							method="POST"
							action="?/act"
							class="relative z-10 flex shrink-0"
							use:enhance={({ submitter }) => {
								pendingId = notification.id;
								pendingAction = (submitter as HTMLButtonElement)?.value ?? '';
								const action = pendingAction;
								return async ({ result, update }) => {
									try {
										if (
											result.type === 'success' &&
											action === 'complete' &&
											typeof result.data?.undoToken === 'string'
										) {
											const undoToken = result.data.undoToken;
											const affected = data.notifications.filter(
												(item) => item.taskId === notification.taskId,
											);
											completed = [
												...completed.filter((item) => item.taskId !== notification.taskId),
												...affected.map((item) => ({
													...item,
													undoEventId: notification.id,
													undoToken,
												})),
											];
										}
										await update();
										if (result.type === 'success' && action === 'undo')
											completed = completed.filter(
												(item) => item.undoToken !== notification.undoToken,
											);
									} finally {
										pendingId = null;
										pendingAction = '';
									}
								};
							}}
						>
							<input type="hidden" name="id" value={notification.undoEventId ?? notification.id} />
							{#if notification.undoToken}<input
									type="hidden"
									name="undoToken"
									value={notification.undoToken}
								/>{/if}
							<Button
								type="submit"
								name="action"
								value={notification.undoToken ? 'undo' : 'complete'}
								variant="ghost"
								size="icon"
								class="h-auto w-12 rounded-none border-r border-border"
								role="checkbox"
								aria-checked={!!notification.undoToken ||
									(pendingId === notification.id && pendingAction === 'complete')}
								aria-label={`${notification.undoToken ? 'Undo completion of' : notification.recurring ? 'Check off' : 'Complete'} ${notification.name}`}
								title={notification.undoToken
									? 'Undo completion'
									: notification.recurring
										? 'Check off this occurrence'
										: 'Complete task'}
								disabled={pendingId !== null}
							>
								<TaskCheckbox
									checked={!!notification.undoToken ||
										(pendingId === notification.id && pendingAction === 'complete')}
									kind={notification.recurring ? 'repeat' : 'complete'}
								/>
							</Button>
							<Button
								type="submit"
								name="action"
								value="snooze"
								variant="ghost"
								size="icon"
								class="h-auto w-12 rounded-none border-r border-border"
								role="checkbox"
								aria-checked={pendingId === notification.id && pendingAction === 'snooze'}
								aria-label={`Snooze ${notification.name} for ${data.snoozeMinutes} minutes`}
								title={`Snooze ${data.snoozeMinutes} minutes`}
								disabled={pendingId !== null || !!notification.undoToken}
							>
								<TaskCheckbox
									checked={pendingId === notification.id && pendingAction === 'snooze'}
									kind="snooze"
								/>
							</Button>
						</form>
					{/snippet}
					<div class="space-y-2">
						{#if notification.parentId !== null}<p class="text-xs text-muted-foreground">
								Parent: <a
									href={`/${notification.parentId}`}
									class="relative z-10 hover:text-primary hover:underline"
									>{notification.parentName}</a
								>
							</p>{:else}<p class="text-xs text-muted-foreground">Top-level task</p>{/if}
						<TodoDescription descrption={notification.description} lineClamp={2} />
						<time datetime={notification.receivedAt} class="block text-xs text-muted-foreground"
							>Received {receivedAt(notification.receivedAt)}</time
						>
					</div>
				</TaskCard>
			</li>
		{/each}
	</ol>
{:else}
	<p class="py-12 text-center text-sm text-muted-foreground">No outstanding notifications.</p>
{/if}
