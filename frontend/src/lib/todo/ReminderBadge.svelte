<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { Bell, Repeat2 } from '@lucide/svelte';
	import { Badge } from '$lib/components/ui/badge';
	import type { Todo } from './todo';

	let { todo, class: className }: { todo: Todo; class?: string } = $props();
	let clientNow = $state<number | null>(null);
	const now = $derived(new Date(clientNow ?? Date.parse(page.data.loadedAt)));
	onMount(() => {
		clientNow = Date.now();
		const timer = window.setInterval(() => {
			clientNow = Date.now();
		}, 60_000);
		return () => window.clearInterval(timer);
	});
	const label = $derived.by(() => {
		const returning = todo.recurring && todo.occurrenceDone;
		const timestamp = returning ? todo.nextOccurrenceAt : todo.nextReminderAt;
		if (!timestamp) return 'No upcoming reminder';
		const next = new Date(timestamp);
		if (next <= now) return returning ? 'Returning shortly' : 'Reminder due';
		const prefix = returning ? 'Back' : 'Reminder';
		const timeZone = page.data.timezone ?? todo.reminders[0]?.timezone ?? 'UTC';
		const locale = page.data.locale;
		const calendar = new Intl.DateTimeFormat('en-US', {
			timeZone,
			year: 'numeric',
			month: 'numeric',
			day: 'numeric',
		});
		const dayNumber = (value: Date) => {
			const parts = Object.fromEntries(
				calendar.formatToParts(value).map((part) => [part.type, part.value]),
			);
			return {
				day: Date.UTC(Number(parts.year), Number(parts.month) - 1, Number(parts.day)) / 86400000,
				year: parts.year,
			};
		};
		const nextDay = dayNumber(next),
			today = dayNumber(now);
		const time = next.toLocaleTimeString(locale, { timeZone, hour: 'numeric', minute: '2-digit' });
		if (nextDay.day === today.day) return `${prefix} today at ${time}`;
		if (nextDay.day === today.day + 1) return `${prefix} tomorrow at ${time}`;
		const date = next.toLocaleDateString(locale, {
			timeZone,
			month: 'short',
			day: 'numeric',
			...(nextDay.year !== today.year ? { year: 'numeric' } : {}),
		});
		return `${prefix} ${date} at ${time}`;
	});
</script>

<Badge variant="secondary" class={className}
	>{#if todo.recurring}<Repeat2 class="size-3" />{:else}<Bell class="size-3" />{/if}{label}</Badge
>
