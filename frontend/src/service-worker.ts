/// <reference lib="webworker" />

import { build, version } from '$service-worker';

const worker = self as unknown as ServiceWorkerGlobalScope;
const cacheName = `todo-static-${version}`;
const offlinePage = '/offline.html';
const immutableAssets = new Set(build.filter((path) => path.includes('/_app/immutable/')));

type ReminderNotification = {
	title: string;
	body?: string;
	recurring?: boolean;
	taskId: number;
	eventId: string;
	token: string;
	snoozeMinutes: number;
};

worker.addEventListener('push', (event) => {
	event.waitUntil(
		(async () => {
			let payload: ReminderNotification;
			try {
				payload = event.data?.json();
			} catch {
				return;
			}
			if (
				!payload ||
				!Number.isInteger(payload.taskId) ||
				payload.taskId < 1 ||
				typeof payload.token !== 'string' ||
				payload.token.length !== 43
			)
				return;
			const options = {
				body: payload.body,
				badge: payload.recurring ? '/icons/repeat-badge.png' : '/icons/task-badge.png',
				tag: `todo-reminder-${payload.eventId}`,
				data: payload,
				actions: [
					{ action: 'snooze', title: `Snooze ${payload.snoozeMinutes} min` },
					{ action: 'complete', title: payload.recurring ? 'Check off' : 'Complete' },
				],
			};
			await worker.registration.showNotification(payload.title, options);
			const clients = await worker.clients.matchAll({ type: 'window', includeUncontrolled: true });
			clients.forEach((client) =>
				client.postMessage({ type: 'reminder-due', taskId: payload.taskId }),
			);
		})(),
	);
});

async function openTask(payload: ReminderNotification, withActions: boolean) {
	const url = new URL(`/${payload.taskId}`, worker.location.origin);
	if (withActions) url.hash = `notification=${encodeURIComponent(payload.token)}`;
	const clients = await worker.clients.matchAll({ type: 'window', includeUncontrolled: true });
	const existing = clients.find((client) => new URL(client.url).origin === url.origin) as
		| WindowClient
		| undefined;
	if (existing) {
		try {
			const navigated = await existing.navigate(url.href);
			await (navigated ?? existing).focus();
			return;
		} catch {
			/* Open a new window if the existing one cannot navigate. */
		}
	}
	await worker.clients.openWindow(url.href);
}

worker.addEventListener('notificationclick', (event) => {
	const payload = event.notification.data as ReminderNotification;
	if (!payload || !Number.isInteger(payload.taskId) || payload.taskId < 1) return;
	event.notification.close();
	event.waitUntil(
		(async () => {
			if (event.action === 'snooze' || event.action === 'complete') {
				try {
					const response = await fetch('/api/push/actions', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ token: payload.token, action: event.action }),
					});
					if (!response.ok) throw new Error('Could not apply notification action');
					const clients = await worker.clients.matchAll({
						type: 'window',
						includeUncontrolled: true,
					});
					clients.forEach((client) =>
						client.postMessage({ type: 'reminder-action', taskId: payload.taskId }),
					);
					return;
				} catch {
					await openTask(payload, true);
					return;
				}
			}
			await openTask(payload, true);
		})(),
	);
});

worker.addEventListener('install', (event) => {
	event.waitUntil(
		(async () => {
			const cache = await caches.open(cacheName);
			await cache.addAll(
				[...immutableAssets, offlinePage].map((url) => new Request(url, { cache: 'reload' })),
			);
			await worker.skipWaiting();
		})(),
	);
});

worker.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			const keys = await caches.keys();
			await Promise.all(
				keys
					.filter((key) => key.startsWith('todo-static-') && key !== cacheName)
					.map((key) => caches.delete(key)),
			);
			await worker.clients.claim();
		})(),
	);
});

worker.addEventListener('fetch', (event) => {
	const request = event.request;
	const url = new URL(request.url);
	if (request.method !== 'GET' || url.origin !== worker.location.origin) return;
	if (request.mode === 'navigate') {
		// Never serve an old application page, login page, or account data from a cache.
		event.respondWith(
			fetch(new Request(request, { cache: 'no-store' })).catch(async () => {
				const cache = await caches.open(cacheName);
				return (
					(await cache.match(offlinePage)) ??
					new Response('You are offline. Reconnect and try again.', {
						status: 503,
						headers: { 'Content-Type': 'text/plain' },
					})
				);
			}),
		);
	} else if (immutableAssets.has(url.pathname)) {
		event.respondWith(
			(async () => {
				const cache = await caches.open(cacheName);
				return (await cache.match(request)) ?? fetch(request);
			})(),
		);
	}
	// API responses, action requests, version.json and manifests always use the network.
});
