import { BACKEND_DOMAIN } from '$env/static/private';
import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';

const handle: RequestHandler = async ({ cookies, params, request, url }) => {
	const headers = { 'Cache-Control': 'private, no-store' };
	const path = params.path ?? '';
	if (!['settings', 'subscriptions', 'actions'].includes(path))
		return json({ message: 'Not found' }, { status: 404, headers });
	if (request.method !== 'GET') {
		const origin = request.headers.get('origin');
		if (
			(origin && origin !== url.origin) ||
			!request.headers.get('content-type')?.startsWith('application/json')
		)
			return json({ message: 'Invalid request' }, { status: 403, headers });
	}
	const token = cookies.get(TOKEN_COOKIE_NAME);
	if (!token && path !== 'actions')
		return json({ message: 'Sign in to manage notifications' }, { status: 401, headers });
	const body = request.method === 'GET' ? undefined : await request.text();
	if (body && body.length > 8192)
		return json({ message: 'Request too large' }, { status: 413, headers });
	try {
		const response = await fetch(`${BACKEND_DOMAIN}/push/${path}`, {
			method: request.method,
			headers: {
				'Content-Type': 'application/json',
				...(token ? { Authorization: `Bearer ${token}` } : {}),
			},
			body,
		});
		const data = await response.json();
		return json(response.ok ? data.response : { message: data.error }, {
			status: response.status,
			headers,
		});
	} catch {
		return json(
			{ message: 'Could not reach the notification service. Try again.' },
			{ status: 502, headers },
		);
	}
};

export const GET = handle;
export const POST = handle;
export const PUT = handle;
export const DELETE = handle;
