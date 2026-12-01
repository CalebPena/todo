/// <reference lib="webworker" />

import { build, version } from '$service-worker';

const worker = self as unknown as ServiceWorkerGlobalScope;
const cacheName = `todo-static-${version}`;
const offlinePage = '/offline.html';
const immutableAssets = new Set(build.filter((path) => path.includes('/_app/immutable/')));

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
