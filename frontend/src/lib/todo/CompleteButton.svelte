<script lang="ts">
	import { enhance } from '$app/forms';
	import { Button } from '$lib/components/ui/button';
	import Check from '$lib/icons/Check.svelte';
	import { Repeat2 } from '@lucide/svelte';
	import type { Todo } from './todo';

	let { todo, iconOnly = false }: { todo: Todo; iconOnly?: boolean } = $props();
	let pending = $state(false);
	let checked = $derived(todo.recurring ? todo.occurrenceDone : todo.completed);
	let actionLabel = $derived(
		todo.recurring ? (checked ? 'Uncheck' : 'Check off') : checked ? 'Reopen' : 'Complete',
	);
</script>

<form
	class="flex flex-1"
	method="POST"
	action="?/complete"
	use:enhance={() => {
		pending = true;
		return async ({ update }) => {
			try {
				await update();
			} finally {
				pending = false;
			}
		};
	}}
>
	<input type="hidden" name="id" value={todo.id} />
	<input type="hidden" name="completed" value={String(!checked)} />
	<Button
		type="submit"
		disabled={pending}
		variant={iconOnly ? 'ghost' : checked ? 'secondary' : 'outline'}
		size={iconOnly ? 'icon' : 'default'}
		class={iconOnly ? 'h-auto w-full rounded-none' : 'flex-1'}
		role={iconOnly ? 'checkbox' : undefined}
		aria-checked={iconOnly ? checked : undefined}
		aria-pressed={iconOnly ? undefined : checked}
		aria-busy={pending}
		aria-label={`${actionLabel} ${todo.name}`}
		title={todo.recurring
			? `${actionLabel} this occurrence; repeats on schedule`
			: `${actionLabel} todo`}
	>
		{#if iconOnly}
			<span
				aria-hidden="true"
				class={[
					'flex size-5 items-center justify-center rounded-sm border transition-colors',
					checked
						? 'border-primary bg-primary text-primary-foreground'
						: 'border-muted-foreground bg-background',
				]}
			>
				{#if todo.recurring}<Repeat2 class="size-3.5" />
				{:else if todo.completed}
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="3"
						stroke-linecap="round"
						stroke-linejoin="round"
						class="size-3.5"
					>
						<path d="m5 12 4 4L19 6" />
					</svg>
				{/if}
			</span>
		{:else if todo.recurring}<Repeat2 class="size-4" />{:else if todo.completed}<span
				aria-hidden="true">↶</span
			>{:else}<Check --fill="currentColor" />{/if}
		{#if !iconOnly}<span>{pending ? 'Saving…' : actionLabel}</span>{/if}
	</Button>
</form>
