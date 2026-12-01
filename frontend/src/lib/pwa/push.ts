export async function pushRequest<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
	const response = await fetch(`/api/push/${path}`, {
		method,
		headers: { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body),
	});
	const data = await response.json();
	if (!response.ok) throw new Error(data.message || 'Could not update notifications.');
	return data as T;
}

export function supportsPush() {
	return (
		window.isSecureContext &&
		'serviceWorker' in navigator &&
		'PushManager' in window &&
		'Notification' in window
	);
}

export async function pushRegistration() {
	if (!supportsPush())
		throw new Error(
			'Push notifications require a supported browser and HTTPS. On iPhone, add this app to your Home Screen first.',
		);
	await navigator.serviceWorker.register('/service-worker.js', {
		scope: '/',
		updateViaCache: 'none',
	});
	return navigator.serviceWorker.ready;
}

export async function enablePush() {
	// Request permission directly from the button gesture, before any network calls (required on iOS).
	if (!supportsPush())
		throw new Error(
			'On iPhone, add this app to your Home Screen and open it there to enable notifications.',
		);
	const permission = await Notification.requestPermission();
	if (permission !== 'granted')
		throw new Error(
			'Notifications are blocked. Allow them in your browser or device settings, then try again.',
		);
	const [registration, settings] = await Promise.all([
		pushRegistration(),
		pushRequest<{ publicKey: string }>('settings'),
	]);
	const key = Uint8Array.from(
		atob(settings.publicKey.replace(/-/g, '+').replace(/_/g, '/')),
		(value) => value.charCodeAt(0),
	);
	const subscription =
		(await registration.pushManager.getSubscription()) ??
		(await registration.pushManager.subscribe({
			userVisibleOnly: true,
			applicationServerKey: key,
		}));
	try {
		await pushRequest('subscriptions', 'POST', subscription.toJSON());
	} catch (err) {
		await subscription.unsubscribe();
		throw err;
	}
	return subscription;
}

export async function disablePush() {
	if (!supportsPush()) return;
	const registration = await navigator.serviceWorker.getRegistration('/');
	const subscription = await registration?.pushManager.getSubscription();
	if (!subscription) return;
	try {
		await pushRequest('subscriptions', 'DELETE', { endpoint: subscription.endpoint });
	} finally {
		// Stop device delivery even if the server is unreachable during logout.
		await subscription.unsubscribe();
		const notifications = await registration?.getNotifications();
		notifications?.forEach((notification) => notification.close());
	}
}

export async function syncPush() {
	if (!supportsPush() || Notification.permission !== 'granted') return;
	const registration = await navigator.serviceWorker.getRegistration('/');
	const subscription = await registration?.pushManager.getSubscription();
	if (subscription) await pushRequest('subscriptions', 'POST', subscription.toJSON());
}
