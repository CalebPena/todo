import { parseDate } from '@internationalized/date';
import { z } from 'zod';
import { localDate, reminderSchema, type ReminderDraft } from './reminder';

export const timeUnits = [
	{ key: 'year', label: 'Year', min: 1, max: 9999 },
	{ key: 'month', label: 'Month', min: 1, max: 12 },
	{ key: 'day', label: 'Day', min: 1, max: 31 },
	{ key: 'hour', label: 'Hour', min: 0, max: 23 },
	{ key: 'minute', label: 'Minute', min: 0, max: 59 },
] as const;

export type Adjustment = { mode: 'keep' | 'offset' | 'set'; value: number };
export type Quickset = Pick<ReminderDraft, 'id' | 'repeat' | 'interval' | 'unit' | 'weekdays'> & {
	name: string;
} & Record<(typeof timeUnits)[number]['key'], Adjustment>;

const adjustmentSchema = z.object({ mode: z.enum(['keep', 'offset', 'set']), value: z.number() });
export const quicksetSchema: z.ZodType<Quickset> = reminderSchema
	.pick({ id: true, repeat: true, interval: true, unit: true, weekdays: true })
	.extend({
		name: z.string(),
		year: adjustmentSchema,
		month: adjustmentSchema,
		day: adjustmentSchema,
		hour: adjustmentSchema,
		minute: adjustmentSchema,
	});

export function newQuickset(): Quickset {
	return {
		id: crypto.randomUUID(),
		name: '',
		year: { mode: 'keep', value: 0 },
		month: { mode: 'keep', value: 0 },
		day: { mode: 'keep', value: 0 },
		hour: { mode: 'keep', value: 0 },
		minute: { mode: 'keep', value: 0 },
		repeat: 'none',
		interval: 1,
		unit: 'days',
		weekdays: [new Date().getDay()],
	};
}

export function applyQuickset(quickset: Quickset, now = new Date()): ReminderDraft {
	let date = parseDate(localDate(now));
	for (const key of ['year', 'month', 'day'] as const) {
		const adjustment = quickset[key];
		if (adjustment.mode === 'offset') {
			date = date.add({ [`${key}s`]: adjustment.value });
		} else if (adjustment.mode === 'set') {
			const next = date.set({ [key]: adjustment.value });
			if (next[key] !== adjustment.value)
				throw new Error('This quickset produces an invalid date. Adjust its day or month.');
			date = next;
		}
	}
	const result = new Date(`${date.toString()}T00:00`);
	result.setHours(now.getHours(), now.getMinutes(), 0, 0);
	for (const key of ['hour', 'minute'] as const) {
		const adjustment = quickset[key];
		if (adjustment.mode === 'keep') continue;
		const value =
			adjustment.value +
			(adjustment.mode === 'offset'
				? key === 'hour'
					? result.getHours()
					: result.getMinutes()
				: 0);
		if (key === 'hour') result.setHours(value);
		else result.setMinutes(value);
	}
	if (!Number.isFinite(result.getTime()) || result.getFullYear() < 1 || result.getFullYear() > 9999)
		throw new Error('This quickset produces a date outside the supported range.');
	return {
		id: crypto.randomUUID(),
		date: localDate(result),
		time: `${String(result.getHours()).padStart(2, '0')}:${String(result.getMinutes()).padStart(2, '0')}`,
		timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
		repeat: quickset.repeat,
		interval: quickset.interval,
		unit: quickset.unit,
		weekdays: [...quickset.weekdays],
	};
}
