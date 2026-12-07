<script lang="ts">
	import Alerts from '$lib/alerts/Alerts.svelte';
	import { Button } from '$lib/components/ui/button';
	import { DropdownMenu } from 'bits-ui';
	import TaskSearch from '$lib/todo/TaskSearch.svelte';
	import KeyboardShortcuts from '$lib/todo/KeyboardShortcuts.svelte';
	import AppUpdates from '$lib/pwa/AppUpdates.svelte';
	import PushSync from '$lib/pwa/PushSync.svelte';
	import { disablePush } from '$lib/pwa/push';
	import { enhance } from '$app/forms';
	import { HOME_PAGE_PATH } from '$lib/constants';
	import type { LayoutProps } from './$types';
	import { page } from '$app/state';
	import './global.css';
	import { onMount, setContext } from 'svelte';
	import { rankingSortContext, type RankingSortState } from '$lib/todo/ranking';
	import { Bell, CalendarDays } from '@lucide/svelte';

	let { children, data }: LayoutProps = $props();
	const rankingSort = $state<RankingSortState>({ sortBy: 'mix' });
	setContext(rankingSortContext, rankingSort);
	let shortcutsOpen = $state(false);
	onMount(() => {
		const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
		document.cookie = `display_timezone=${encodeURIComponent(timezone)}; Path=/; Max-Age=31536000; SameSite=Lax${location.protocol === 'https:' ? '; Secure' : ''}`;
	});
</script>

<Alerts />
<AppUpdates />
{#if data.loggedIn}<PushSync />{/if}
{#if data.loggedIn}<KeyboardShortcuts bind:open={shortcutsOpen} />{/if}
<header class="border-b bg-muted/40">
	<nav
		aria-label="Main navigation"
		class="mx-auto flex min-h-16 max-w-7xl flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-2 sm:flex-nowrap"
	>
		<Button href={HOME_PAGE_PATH} variant="link" class="h-auto p-0 text-xl font-bold tracking-tight"
			>Todos</Button
		>
		{#if data.loggedIn}
			<TaskSearch
				localAvailable={page.route.id === '/[[todoId]]'}
				tasks={page.data.todos ?? []}
				parentName={page.data.todo?.name ?? null}
			/>
			<div class="flex shrink-0 items-center gap-2">
				<Button
					href="/calendar"
					variant="outline"
					size="icon"
					aria-label="Task calendar"
					title="Calendar"><CalendarDays class="size-4" /></Button
				>
				<Button
					href="/notifications"
					variant="outline"
					class="gap-1.5 px-2.5"
					aria-label={`Notifications, ${data.notificationCount} outstanding`}
					title="Notifications"
					><Bell class="size-4" /><span class="text-xs font-medium tabular-nums"
						>{data.notificationCount}</span
					></Button
				>
				<DropdownMenu.Root>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Button
								{...props}
								variant="outline"
								size="icon"
								class="rounded-full"
								aria-label="Profile menu"
							>
								<svg
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									stroke-width="1.75"
									class="size-5"
									aria-hidden="true"
									><circle cx="12" cy="8" r="4" /><path d="M4 21v-2a8 8 0 0 1 16 0v2" /></svg
								>
							</Button>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Portal>
						<DropdownMenu.Content
							align="end"
							sideOffset={6}
							class="z-50 min-w-44 rounded-md border bg-popover p-1 text-popover-foreground shadow-md"
						>
							<DropdownMenu.Item>
								{#snippet child({ props })}<a
										{...props}
										href="/reminder-quicksets"
										class="block cursor-default rounded-sm px-3 py-2 text-sm outline-none data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground"
										>Reminder settings</a
									>{/snippet}
							</DropdownMenu.Item>
							<DropdownMenu.Item>
								{#snippet child({ props })}<a
										{...props}
										href="/connect-mcp"
										class="block cursor-default rounded-sm px-3 py-2 text-sm outline-none data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground"
										>Connect MCP</a
									>{/snippet}
							</DropdownMenu.Item>
							<DropdownMenu.Item
								onclick={() => (shortcutsOpen = true)}
								class="cursor-default rounded-sm px-3 py-2 text-sm outline-none data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground"
								>Keyboard shortcuts</DropdownMenu.Item
							>
							<DropdownMenu.Separator class="my-1 h-px bg-border" />
							<form
								method="POST"
								action="/login?/logout"
								use:enhance={async () => {
									try {
										await disablePush();
									} catch {
										/* Do not block logout when offline. */
									}
									return async ({ update }) => {
										await update();
									};
								}}
							>
								<DropdownMenu.Item>
									{#snippet child({ props })}<button
											{...props}
											type="submit"
											class="block w-full cursor-default rounded-sm px-3 py-2 text-left text-sm outline-none data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground"
											>Log out</button
										>{/snippet}
								</DropdownMenu.Item>
							</form>
						</DropdownMenu.Content>
					</DropdownMenu.Portal>
				</DropdownMenu.Root>
			</div>
		{/if}
	</nav>
</header>
<main class="mx-auto max-w-7xl p-4">{@render children()}</main>
