<script lang="ts">
	import { goto, afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import { Keyboard } from '@lucide/svelte';
	import { dispatchShortcut, shortcuts } from './shortcuts';

	let open = $state(false);
	afterNavigate(() => {
		open = false;
	});
	function keydown(event: KeyboardEvent) {
		if (
			!page.data.loggedIn ||
			event.defaultPrevented ||
			event.repeat ||
			event.isComposing ||
			event.ctrlKey ||
			event.metaKey ||
			event.altKey
		)
			return;
		const focused = document.activeElement;
		if (
			focused instanceof Element &&
			focused.closest(
				'input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="textbox"], [role="combobox"]',
			)
		)
			return;
		if (
			document.querySelector(
				'[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"]',
			)
		)
			return;
		const shortcut = shortcuts.find((item) => item.key === event.key);
		if (!shortcut || (shortcut.taskPage && page.route.id !== '/[[todoId]]')) return;
		event.preventDefault();
		if (shortcut.action === 'help') open = true;
		else if (shortcut.action === 'home') void goto('/');
		else dispatchShortcut(shortcut.action);
	}
</script>

<svelte:window onkeydown={keydown} />
<Dialog.Root bind:open>
	<Dialog.Trigger>
		{#snippet child({ props })}<Button
				{...props}
				variant="ghost"
				size="icon"
				class="hidden sm:inline-flex"
				aria-label="Keyboard shortcuts"
				aria-keyshortcuts="h"
				title="Keyboard shortcuts (h)"><Keyboard class="size-4" /></Button
			>{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="max-h-[85dvh] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>Keyboard shortcuts</Dialog.Title>
			<Dialog.Description
				>Available outside text fields and dialogs. Task actions apply to the task you are viewing.</Dialog.Description
			>
		</Dialog.Header>
		<dl class="space-y-3">
			{#each shortcuts as shortcut (shortcut.key)}
				<div class="flex items-center justify-between gap-4">
					<dt class="text-sm">{shortcut.label}</dt>
					<dd>
						<kbd
							class="inline-flex min-w-7 justify-center rounded border bg-muted px-2 py-1 font-mono text-xs"
							>{shortcut.key}</kbd
						>
					</dd>
				</div>
			{/each}
			<div class="flex items-center justify-between gap-4">
				<dt class="text-sm">Close search or dialog</dt>
				<dd><kbd class="rounded border bg-muted px-2 py-1 font-mono text-xs">Esc</kbd></dd>
			</div>
		</dl>
	</Dialog.Content>
</Dialog.Root>
