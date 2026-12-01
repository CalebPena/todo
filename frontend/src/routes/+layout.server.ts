import { TOKEN_COOKIE_NAME } from '$lib/constants';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ cookies, request }) => {
	const loggedIn = cookies.get(TOKEN_COOKIE_NAME) !== undefined;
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
		timezone,
		locale,
	};
};
