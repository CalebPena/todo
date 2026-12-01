<script lang="ts">
	import { dev } from '$app/environment';
	import { base } from '$app/paths';
	import { updated } from '$app/state';
	import { Button } from '$lib/components/ui/button';
	import { onMount } from 'svelte';

	let refreshing = $state(false);
	onMount(() => {
		if (dev) return;
		let registration: ServiceWorkerRegistration | undefined;
		let checking = false;
		let disposed = false;
		async function checkForUpdate() {
			if (checking || document.visibilityState !== 'visible') return;
			checking = true;
			try {
				await Promise.allSettled([updated.check(), registration?.update()]);
			} finally {
				checking = false;
			}
		}
		if ('serviceWorker' in navigator) {
			void navigator.serviceWorker
				.register(`${base}/service-worker.js`, { scope: `${base}/`, updateViaCache: 'none' })
				.then((value) => {
					if (!disposed) {
						registration = value;
						void checkForUpdate();
					}
				})
				.catch(() => {
					/* A failed offline install must not prevent using the online app. */
				});
		}
		void checkForUpdate();
		document.addEventListener('visibilitychange', checkForUpdate);
		window.addEventListener('focus', checkForUpdate);
		window.addEventListener('online', checkForUpdate);
		const timer = window.setInterval(checkForUpdate, 60_000);
		return () => {
			disposed = true;
			window.clearInterval(timer);
			document.removeEventListener('visibilitychange', checkForUpdate);
			window.removeEventListener('focus', checkForUpdate);
			window.removeEventListener('online', checkForUpdate);
		};
	});
</script>

{#if updated.current}
	<div
		class="fixed inset-x-4 bottom-4 z-[1000] mx-auto flex max-w-md items-center justify-between gap-3 rounded-lg border bg-background p-4 shadow-lg"
		role="status"
	>
		<div>
			<p class="text-sm font-semibold">Update available</p>
			<p class="text-xs text-muted-foreground">Finish your changes, then refresh.</p>
		</div>
		<Button
			size="sm"
			disabled={refreshing}
			onclick={() => {
				refreshing = true;
				window.location.reload();
			}}>{refreshing ? 'Updating…' : 'Update now'}</Button
		>
	</div>
{/if}
