import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ cookies }) => {
	if (!cookies.get(TOKEN_COOKIE_NAME)) redirect(303, '/login?redirect=/reminder-quicksets');
};
