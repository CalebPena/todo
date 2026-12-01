import type { Handle } from '@sveltejs/kit';

export const handle: Handle = async ({ event, resolve }) => {
	const response = await resolve(event);
	if (
		response.headers.get('content-type')?.includes('text/html') &&
		!response.headers.has('cache-control')
	) {
		response.headers.set('cache-control', 'private, no-cache');
	}
	return response;
};
