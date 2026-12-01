<script lang="ts">
	import CalendarIcon from '@lucide/svelte/icons/calendar';
	import { parseDate } from '@internationalized/date';
	import { DateField } from 'bits-ui';
	import { Calendar } from '$lib/components/ui/calendar';
	import { Button } from '$lib/components/ui/button';
	import * as Popover from '$lib/components/ui/popover';

	let {
		id,
		value = $bindable(''),
		min,
		label = 'Date',
		onchange,
	}: {
		id: string;
		value?: string;
		min?: string;
		label?: string;
		onchange?: () => void;
	} = $props();
	let open = $state(false);
	let selected = $derived(value ? parseDate(value) : undefined);
	let minimum = $derived(min ? parseDate(min) : undefined);
</script>

<Popover.Root bind:open>
	<div class="relative">
		<DateField.Root
			bind:value={
				() => selected,
				(day) => {
					value = day?.toString() ?? '';
					onchange?.();
				}
			}
			minValue={minimum}
			required
			granularity="day"
		>
			<DateField.Input
				{id}
				name={id}
				aria-label={label}
				class="flex h-8 w-full min-w-0 items-center rounded-lg border border-input bg-transparent py-1 pr-9 pl-2.5 text-base shadow-xs transition-colors focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50 data-invalid:border-destructive md:text-sm dark:bg-input/30"
			>
				{#snippet children({ segments })}
					{#each segments as segment, index (index)}
						{#if segment.part === 'literal'}<span class="text-muted-foreground"
								>{segment.value}</span
							>
						{:else}<DateField.Segment
								part={segment.part}
								class="rounded-sm px-0.5 tabular-nums outline-none focus:bg-primary focus:text-primary-foreground data-placeholder:text-muted-foreground"
								>{segment.value}</DateField.Segment
							>{/if}
					{/each}
				{/snippet}
			</DateField.Input>
		</DateField.Root>
		<Popover.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					type="button"
					variant="ghost"
					size="icon"
					aria-label={`Choose ${label.toLowerCase()} from calendar`}
					class="absolute top-0 right-0 size-8"
				>
					<CalendarIcon class="size-4 shrink-0 text-muted-foreground" />
				</Button>
			{/snippet}
		</Popover.Trigger>
	</div>
	<Popover.Content align="start" class="w-auto p-0">
		<Calendar
			type="single"
			value={selected}
			minValue={minimum}
			initialFocus
			onValueChange={(day) => {
				if (!day) return;
				value = day.toString();
				open = false;
				onchange?.();
			}}
		/>
	</Popover.Content>
</Popover.Root>
