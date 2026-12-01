<script lang="ts">
	import { Clock, Repeat2 } from '@lucide/svelte';

	let {
		checked = false,
		kind = 'complete',
	}: {
		checked?: boolean;
		kind?: 'complete' | 'repeat' | 'snooze';
	} = $props();
</script>

<span
	aria-hidden="true"
	class={[
		'box-border flex size-5 min-h-5 min-w-5 shrink-0 items-center justify-center rounded-sm border transition-colors',
		checked
			? 'border-primary bg-primary text-primary-foreground'
			: 'border-muted-foreground bg-background',
	]}
>
	{#if kind === 'repeat'}<Repeat2 class="size-3.5" />
	{:else if kind === 'snooze'}<Clock class="size-3.5" />
	{:else if checked}
		<svg
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="3"
			stroke-linecap="round"
			stroke-linejoin="round"
			class="size-3.5"><path d="m5 12 4 4L19 6" /></svg
		>
	{/if}
</span>
