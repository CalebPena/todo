<script lang="ts" generics="T extends string">
	import * as Select from '$lib/components/ui/select';

	let {
		id,
		value = $bindable(),
		options,
		label,
	}: {
		id: string;
		value: T;
		options: { value: T; label: string }[];
		label?: string;
	} = $props();
	let selected = $derived(options.find((option) => option.value === value));
</script>

<Select.Root
	type="single"
	{value}
	onValueChange={(next) => {
		const option = options.find((option) => option.value === next);
		if (option) value = option.value;
	}}
>
	<Select.Trigger {id} class="w-full" aria-label={label}>
		<Select.Value>{selected?.label}</Select.Value>
	</Select.Trigger>
	<Select.Content>
		{#each options as option (option.value)}<Select.Item value={option.value} label={option.label}
				>{option.label}</Select.Item
			>{/each}
	</Select.Content>
</Select.Root>
