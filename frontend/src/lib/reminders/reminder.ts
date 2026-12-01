import { z } from 'zod';
import { parseDateTime } from '@internationalized/date';

export type Repeat = 'none' | 'daily' | 'weekly' | 'monthly' | 'yearly' | 'custom';
export type RepeatUnit = 'days' | 'weeks' | 'months' | 'years';
export type ReminderDraft = {
	id: string;
	date: string;
	time: string;
	timezone: string;
	repeat: Repeat;
	interval: number;
	unit: RepeatUnit;
	weekdays: number[];
};

export const reminderSchema = z.object({
	id: z.string(),
	date: z.string(),
	time: z.string(),
	timezone: z.string(),
	repeat: z.enum(['none', 'daily', 'weekly', 'monthly', 'yearly', 'custom']),
	interval: z.number(),
	unit: z.enum(['days', 'weeks', 'months', 'years']),
	weekdays: z.array(z.number()),
}) satisfies z.ZodType<ReminderDraft>;

export const weekdays = [
	{ value: 0, short: 'S', label: 'Sunday' },
	{ value: 1, short: 'M', label: 'Monday' },
	{ value: 2, short: 'T', label: 'Tuesday' },
	{ value: 3, short: 'W', label: 'Wednesday' },
	{ value: 4, short: 'T', label: 'Thursday' },
	{ value: 5, short: 'F', label: 'Friday' },
	{ value: 6, short: 'S', label: 'Saturday' },
];

export function localDate(date: Date) {
	return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

export function isPastReminder(reminder: ReminderDraft, now: number) {
	return (
		reminder.repeat === 'none' &&
		parseDateTime(`${reminder.date}T${reminder.time}`).toDate(reminder.timezone).getTime() <= now
	);
}

export function describeReminder(reminder: ReminderDraft) {
	const date = new Date(`${reminder.date}T${reminder.time}`);
	const when = new Intl.DateTimeFormat(undefined, {
		month: 'short',
		day: 'numeric',
		year: 'numeric',
		hour: 'numeric',
		minute: '2-digit',
	}).format(date);
	let recurrence =
		reminder.repeat === 'none'
			? 'Once'
			: reminder.repeat === 'custom'
				? `Every ${reminder.interval} ${reminder.interval === 1 ? reminder.unit.slice(0, -1) : reminder.unit}`
				: ({ daily: 'Daily', weekly: 'Weekly', monthly: 'Monthly', yearly: 'Yearly' } as const)[
						reminder.repeat
					];
	if (reminder.repeat === 'weekly' || (reminder.repeat === 'custom' && reminder.unit === 'weeks')) {
		recurrence += ` on ${weekdays
			.filter((day) => reminder.weekdays.includes(day.value))
			.map((day) => day.label.slice(0, 3))
			.join(', ')}`;
	}
	return { when, recurrence };
}
