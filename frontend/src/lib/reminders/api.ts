export async function reminderRequest<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
	const response = await fetch(`/api/reminders/${path}`, {
		method,
		headers: { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body),
	});
	const data = await response.json();
	if (!response.ok) throw new Error(data.message || 'Could not save reminders. Try again.');
	return data as T;
}
