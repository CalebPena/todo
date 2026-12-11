<script lang="ts">
	import { goto, afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import * as Dialog from '$lib/components/ui/dialog';
	import { dispatchShortcut, shortcuts } from './shortcuts';

	let { open = $bindable(false) }: { open?: boolean } = $props();
	afterNavigate(() => {
		open = false;
	});
	function keydown(event: KeyboardEvent) {
		if (
			!page.data.loggedIn ||
			event.defaultPrevented ||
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
		if (event.repeat && shortcut.action !== 'focus-next' && shortcut.action !== 'focus-previous')
			return;
		if (
			shortcut.action === 'open-focused' &&
			!(focused instanceof Element && focused.matches('[data-task-list-item]'))
		)
			return;
		event.preventDefault();
		if (shortcut.action === 'help') open = true;
		else if (shortcut.action === 'home') void goto('/');
		else dispatchShortcut(shortcut.action);
	}
</script>

<svelte:window onkeydown={keydown} />
<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[85dvh] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>Keyboard shortcuts</Dialog.Title>
			<Dialog.Description
				>Available outside text fields and dialogs. Use arrows or j/k to focus a task in the list.</Dialog.Description
			>
		</Dialog.Header>
		<dl class="space-y-3">
			{#each shortcuts as shortcut (shortcut.key)}
				<div class="flex items-center justify-between gap-4">
					<dt class="text-sm">{shortcut.label}</dt>
					<dd>
						<kbd
							class="inline-flex min-w-7 justify-center rounded border bg-muted px-2 py-1 font-mono text-xs"
							>{shortcut.key === 'ArrowDown'
								? '↓'
								: shortcut.key === 'ArrowUp'
									? '↑'
									: shortcut.key}</kbd
						>
					</dd>
				</div>
			{/each}
			<div class="flex items-center justify-between gap-4">
				<dt class="text-sm">Undo last choice while ranking</dt>
				<dd><kbd class="rounded border bg-muted px-2 py-1 font-mono text-xs">u</kbd></dd>
			</div>
			<div class="flex items-center justify-between gap-4">
				<dt class="text-sm">Close search or dialog</dt>
				<dd><kbd class="rounded border bg-muted px-2 py-1 font-mono text-xs">Esc</kbd></dd>
			</div>
		</dl>
	</Dialog.Content>
</Dialog.Root>
