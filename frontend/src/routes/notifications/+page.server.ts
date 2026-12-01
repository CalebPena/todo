import { BACKEND_DOMAIN } from '$env/static/private';
import { actionWrapper, requestApi } from '$lib/api/helpers';
import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { responseSchemaWrapper, validateApiInput } from '$lib/schemas';
import { isHttpError, redirect, type Cookies } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';

const notificationSchema = z.object({
	id: z.string(),
	taskId: z.number(),
	name: z.string(),
	description: z.string(),
	parentId: z.number().nullable(),
	parentName: z.string().nullable(),
	recurring: z.boolean(),
	receivedAt: z.string(),
});

function tokenFor(cookies: Cookies) {
	const token = cookies.get(TOKEN_COOKIE_NAME);
	if (!token) redirect(303, '/login?redirect=/notifications');
	return token;
}

export const load: PageServerLoad = async ({ cookies }) => {
	try {
		const { data } = await requestApi(
			`${BACKEND_DOMAIN}/push/notifications`,
			responseSchemaWrapper(
				z.object({ notifications: z.array(notificationSchema), snoozeMinutes: z.number() }),
			),
			'GET',
			undefined,
			tokenFor(cookies),
		);
		return data.response;
	} catch (err) {
		if (isHttpError(err) && (err.status === 401 || err.status === 403)) {
			cookies.delete(TOKEN_COOKIE_NAME, { path: '/' });
			redirect(303, '/login?redirect=/notifications');
		}
		throw err;
	}
};

export const actions: Actions = {
	act: actionWrapper(async ({ cookies, request }) => {
		const token = tokenFor(cookies);
		const form = await request.formData();
		const id = validateApiInput(z.string().uuid(), form.get('id'));
		const action = validateApiInput(z.enum(['complete', 'snooze', 'undo']), form.get('action'));
		const body =
			action === 'undo'
				? { undoToken: validateApiInput(z.string().uuid(), form.get('undoToken')) }
				: { action };
		const { data } = await requestApi(
			`${BACKEND_DOMAIN}/push/notifications/${id}/${action === 'undo' ? 'undo' : 'actions'}`,
			responseSchemaWrapper(
				z.object({
					taskId: z.number(),
					action: z.string(),
					recurring: z.boolean(),
					undoToken: z.string().nullable().optional(),
				}),
			),
			'POST',
			body,
			token,
		);
		return { success: true, undoToken: data.response.undoToken };
	}),
};
