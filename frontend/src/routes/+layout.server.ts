import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { BACKEND_DOMAIN } from '$env/static/private';
import { requestApi } from '$lib/api/helpers';
import { responseSchemaWrapper } from '$lib/schemas';
import { isHttpError } from '@sveltejs/kit';
import { z } from 'zod';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ cookies, request }) => {
	const token = cookies.get(TOKEN_COOKIE_NAME);
	let loggedIn = token !== undefined;
	let notificationCount = 0;
	if (token) {
		try {
			const { data } = await requestApi(
				`${BACKEND_DOMAIN}/push/notifications/count`,
				responseSchemaWrapper(z.object({ count: z.number().int().nonnegative() })),
				'GET',
				undefined,
				token,
			);
			notificationCount = data.response.count;
		} catch (err) {
			if (isHttpError(err) && (err.status === 401 || err.status === 403)) {
				cookies.delete(TOKEN_COOKIE_NAME, { path: '/' });
				loggedIn = false;
			} else {
				throw err;
			}
		}
	}
	let timezone = cookies.get('display_timezone') ?? null;
	let locale = request.headers.get('accept-language')?.split(',')[0].split(';')[0] || 'en-US';
	try {
		new Intl.DateTimeFormat(locale);
	} catch {
		locale = 'en-US';
	}
	try {
		if (timezone) new Intl.DateTimeFormat(locale, { timeZone: timezone });
	} catch {
		timezone = null;
	}

	return {
		loggedIn,
		notificationCount,
		timezone,
		locale,
	};
};
