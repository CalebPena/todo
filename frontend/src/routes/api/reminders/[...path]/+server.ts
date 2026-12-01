import { BACKEND_DOMAIN } from '$env/static/private';
import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

const handle: RequestHandler = async ({ cookies, params, request, url }) => {
	const headers = { 'Cache-Control': 'private, no-store' };
	if (request.method !== 'GET') {
		const origin = request.headers.get('origin');
		if (origin && origin !== url.origin)
			return json({ message: 'Invalid request origin' }, { status: 403, headers });
		if (
			['POST', 'PUT'].includes(request.method) &&
			!request.headers.get('content-type')?.startsWith('application/json')
		)
			return json({ message: 'Expected JSON' }, { status: 415, headers });
	}
	const token = cookies.get(TOKEN_COOKIE_NAME);
	if (!token) return json({ message: 'Sign in to manage reminders' }, { status: 401, headers });
	const path = params.path ?? '';
	if (path !== 'quicksets/default' && !/^(quicksets|tasks\/[1-9]\d*)(\/[0-9a-f-]{36})?$/.test(path))
		return json({ message: 'Not found' }, { status: 404, headers });
	const backendPath = path.startsWith('quicksets')
		? path.replace('quicksets', 'reminder-quicksets')
		: path.replace(/^tasks\/(\d+)/, 'todos/$1/reminders');
	try {
		const response = await fetch(`${BACKEND_DOMAIN}/${backendPath}`, {
			method: request.method,
			headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
			body: ['POST', 'PUT'].includes(request.method) ? await request.text() : undefined,
		});
		const data = await response.json();
		return json(response.ok ? data.response : { message: data.error }, {
			status: response.status,
			headers,
		});
	} catch {
		return json(
			{ message: 'Could not reach the reminder service. Try again.' },
			{ status: 502, headers },
		);
	}
};

export const GET = handle;
export const POST = handle;
export const PUT = handle;
export const DELETE = handle;
