<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { syncPush } from './push';

	onMount(() => {
		void syncPush().catch(() => {
			/* Settings offers an explicit retry if subscription sync fails. */
		});
		const update = (event: MessageEvent) => {
			if (event.data?.type === 'reminder-action' || event.data?.type === 'reminder-due')
				void invalidateAll();
		};
		if ('serviceWorker' in navigator) navigator.serviceWorker.addEventListener('message', update);
		return () => {
			if ('serviceWorker' in navigator)
				navigator.serviceWorker.removeEventListener('message', update);
		};
	});
</script>
