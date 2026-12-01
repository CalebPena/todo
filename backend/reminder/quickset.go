package reminder

import "time"

// Match browser Date setters: choose the earlier repeated time and move forward across DST gaps.
func localTime(year int, month time.Month, day, hour, minute int, location *time.Location) time.Time {
	wall := time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
	base := time.Date(year, month, day, hour, minute, 0, 0, location)
	_, before := base.Add(-36 * time.Hour).Zone()
	_, after := base.Add(36 * time.Hour).Zone()
	var match, latest time.Time
	for _, offset := range []int{before, after} {
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(location)
		if latest.IsZero() || candidate.After(latest) {
			latest = candidate
		}
		if candidate.Year() == wall.Year() && candidate.Month() == wall.Month() && candidate.Day() == wall.Day() && candidate.Hour() == wall.Hour() && candidate.Minute() == wall.Minute() && (match.IsZero() || candidate.Before(match)) {
			match = candidate
		}
	}
	if !match.IsZero() {
		return match
	}
	return latest
}

func ApplyQuickset(q Quickset, now time.Time, timezone string) (Reminder, error) {
	if timezone == "" {
		return Reminder{}, ValidationError("Supply the user's IANA timezone")
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Reminder{}, ValidationError("Choose a valid timezone")
	}
	now = now.In(location)
	date := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, location)
	clamp := func(year int, month time.Month, day int) (time.Time, error) {
		if year < 1 || year > 9999 {
			return time.Time{}, ValidationError("Quickset produces a date outside the supported range")
		}
		last := time.Date(year, month+1, 0, 12, 0, 0, 0, location).Day()
		if day > last {
			day = last
		}
		return time.Date(year, month, day, 12, 0, 0, 0, location), nil
	}
	if q.Year.Mode != "keep" {
		year := q.Year.Value
		if q.Year.Mode == "offset" {
			year += date.Year()
		}
		date, err = clamp(year, date.Month(), date.Day())
		if err != nil {
			return Reminder{}, err
		}
	}
	if q.Month.Mode != "keep" {
		month := q.Month.Value
		if q.Month.Mode == "offset" {
			month += int(date.Month())
		}
		first := time.Date(date.Year(), time.Month(month), 1, 12, 0, 0, 0, location)
		date, err = clamp(first.Year(), first.Month(), date.Day())
		if err != nil {
			return Reminder{}, err
		}
	}
	if q.Day.Mode == "offset" {
		date = date.AddDate(0, 0, q.Day.Value)
	} else if q.Day.Mode == "set" {
		date, err = clamp(date.Year(), date.Month(), q.Day.Value)
		if err != nil {
			return Reminder{}, err
		}
		if date.Day() != q.Day.Value {
			return Reminder{}, ValidationError("Quickset produces an invalid date; adjust its day or month")
		}
	}
	result := localTime(date.Year(), date.Month(), date.Day(), now.Hour(), now.Minute(), location)
	if q.Hour.Mode != "keep" {
		hour := q.Hour.Value
		if q.Hour.Mode == "offset" {
			hour += result.Hour()
		}
		result = localTime(result.Year(), result.Month(), result.Day(), hour, result.Minute(), location)
	}
	if q.Minute.Mode != "keep" {
		minute := q.Minute.Value
		if q.Minute.Mode == "offset" {
			minute += result.Minute()
		}
		result = localTime(result.Year(), result.Month(), result.Day(), result.Hour(), minute, location)
	}
	if result.Year() < 1 || result.Year() > 9999 {
		return Reminder{}, ValidationError("Quickset produces a date outside the supported range")
	}
	id, err := NewID()
	if err != nil {
		return Reminder{}, err
	}
	return Reminder{ID: id, Date: result.Format("2006-01-02"), Time: result.Format("15:04"), Timezone: timezone, Schedule: q.Schedule}, nil
}
