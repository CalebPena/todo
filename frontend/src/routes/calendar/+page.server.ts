import { BACKEND_DOMAIN } from '$env/static/private';
import { actionWrapper, requestApi } from '$lib/api/helpers';
import { setCompleted } from '$lib/todo/api.server';
import { TOKEN_COOKIE_NAME } from '$lib/constants';
import { responseSchemaWrapper, validateApiInput } from '$lib/schemas';
import { error, isHttpError, redirect } from '@sveltejs/kit';
import { z } from 'zod';
import type { Actions, PageServerLoad } from './$types';

const calendarTaskSchema = z.object({
	id: z.number(),
	name: z.string(),
	at: z.string(),
	completed: z.boolean(),
	recurring: z.boolean(),
	occurrenceDone: z.boolean(),
});
const calendarSchema = z.object({
	month: z.string(),
	days: z.array(
		z.object({
			date: z.string(),
			created: z.number(),
			completed: z.number(),
			net: z.number(),
			reminders: z.number(),
			createdTasks: z.array(calendarTaskSchema),
			closedTasks: z.array(calendarTaskSchema),
			scheduledTasks: z.array(calendarTaskSchema),
		}),
	),
});

export const load: PageServerLoad = async ({ cookies, url }) => {
	const token = cookies.get(TOKEN_COOKIE_NAME);
	if (!token) redirect(303, '/login?redirect=/calendar');
	const timezone = cookies.get('display_timezone') ?? 'UTC';
	const params = new URLSearchParams({ timezone });
	const month = url.searchParams.get('month');
	if (month) {
		if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(month)) error(400, 'Choose a valid month');
		params.set('month', month);
	}
	try {
		const { data } = await requestApi(
			`${BACKEND_DOMAIN}/todos/calendar?${params}`,
			responseSchemaWrapper(calendarSchema),
			'GET',
			undefined,
			token,
		);
		return { ...data.response, loadedAt: new Date().toISOString() };
	} catch (err) {
		if (isHttpError(err) && (err.status === 401 || err.status === 403)) {
			cookies.delete(TOKEN_COOKIE_NAME, { path: '/' });
			redirect(303, '/login?redirect=/calendar');
		}
		throw err;
	}
};

export const actions: Actions = {
	complete: actionWrapper(async ({ cookies, request }) => {
		const token = cookies.get(TOKEN_COOKIE_NAME);
		if (!token) redirect(303, '/login?redirect=/calendar');
		const form = await request.formData();
		const id = validateApiInput(z.coerce.number().int().positive(), form.get('id'));
		const completed = validateApiInput(z.enum(['true', 'false']), form.get('completed'));
		const task = await setCompleted(id, completed === 'true', token);
		return { success: true, task };
	}),
};
