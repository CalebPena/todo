<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Card from '$lib/components/ui/card';

	let {
		name,
		href,
		muted = false,
		completed = false,
		actions,
		badges,
		children,
		trailing,
	}: {
		name: string;
		href: string;
		muted?: boolean;
		completed?: boolean;
		actions: Snippet;
		badges?: Snippet;
		children: Snippet;
		trailing?: Snippet;
	} = $props();
</script>

<Card.Root
	class={[
		'gap-3 rounded-lg py-0 transition-[opacity,background-color] duration-500 motion-reduce:transition-none',
		muted && 'bg-muted opacity-60',
	]}
>
	<Card.Content class="flex items-stretch px-0">
		{@render actions()}
		<div class="relative min-w-0 flex-1 px-4 py-3 transition-colors hover:bg-muted/50">
			<div class="mb-2 flex min-w-0 flex-wrap items-center gap-2">
				<a
					{href}
					aria-label={`View ${name}`}
					class={[
						'min-w-0 max-w-full text-xl font-semibold [overflow-wrap:anywhere] after:absolute after:inset-0 focus-visible:outline-none focus-visible:after:outline-2 focus-visible:after:-outline-offset-2 focus-visible:after:outline-ring',
						muted ? 'text-muted-foreground' : 'text-primary',
						completed && 'line-through',
					]}>{name}</a
				>
				{@render badges?.()}
			</div>
			{@render children()}
		</div>
		{@render trailing?.()}
	</Card.Content>
</Card.Root>
