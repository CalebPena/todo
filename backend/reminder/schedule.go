package reminder

import "time"

// NextFire returns the next occurrence strictly after after, using local calendar units.
func NextFire(r Reminder, after time.Time) (*time.Time, error) {
	location, err := time.LoadLocation(r.Timezone)
	if err != nil {
		return nil, err
	}
	calendarDate, err := time.Parse("2006-01-02", r.Date)
	if err != nil {
		return nil, err
	}
	clock, err := time.Parse("15:04", r.Time)
	if err != nil {
		return nil, err
	}
	start := localTime(calendarDate.Year(), calendarDate.Month(), calendarDate.Day(), clock.Hour(), clock.Minute(), location)
	if r.Repeat == "none" {
		if start.After(after) {
			return &start, nil
		}
		return nil, nil
	}
	step, unit := 1, r.Repeat
	if r.Repeat == "custom" {
		step, unit = r.Interval, r.Unit
	}
	if step < 1 {
		return nil, ValidationError("Invalid repeat interval")
	}
	now := after.In(location)
	date := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, location)
	anchor := time.Date(calendarDate.Year(), calendarDate.Month(), calendarDate.Day(), 12, 0, 0, 0, location)
	if date.Before(anchor) {
		date = anchor
	}
	dayNumber := func(t time.Time) int64 {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
	}
	candidate := func(date time.Time) *time.Time {
		value := localTime(date.Year(), date.Month(), date.Day(), clock.Hour(), clock.Minute(), location)
		if !value.Before(start) && value.After(after) {
			return &value
		}
		return nil
	}
	switch unit {
	case "daily", "days":
		days := int(dayNumber(date) - dayNumber(anchor))
		if remainder := days % step; remainder != 0 {
			date = date.AddDate(0, 0, step-remainder)
		}
		if value := candidate(date); value != nil {
			return value, nil
		}
		date = date.AddDate(0, 0, step)
		if date.Year() <= 9999 {
			return candidate(date), nil
		}
	case "weekly", "weeks":
		weekStart := anchor.AddDate(0, 0, -(int(anchor.Weekday())+6)%7)
		for date.Year() <= 9999 {
			week := int((dayNumber(date) - dayNumber(weekStart)) / 7)
			if remainder := week % step; remainder != 0 {
				date = date.AddDate(0, 0, (step-remainder)*7-(int(date.Weekday())+6)%7)
				continue
			}
			for _, weekday := range r.Weekdays {
				if int(date.Weekday()) == weekday {
					if value := candidate(date); value != nil {
						return value, nil
					}
				}
			}
			date = date.AddDate(0, 0, 1)
		}
	case "monthly", "months":
		month := (date.Year()-anchor.Year())*12 + int(date.Month()-anchor.Month())
		if remainder := month % step; remainder != 0 {
			month += step - remainder
		}
		for {
			first := time.Date(anchor.Year(), anchor.Month()+time.Month(month), 1, 12, 0, 0, 0, location)
			if first.Year() > 9999 {
				break
			}
			if time.Date(first.Year(), first.Month()+1, 0, 12, 0, 0, 0, location).Day() >= anchor.Day() {
				day := time.Date(first.Year(), first.Month(), anchor.Day(), 12, 0, 0, 0, location)
				if value := candidate(day); value != nil {
					return value, nil
				}
			}
			month += step
		}
	case "yearly", "years":
		year := date.Year() - anchor.Year()
		if remainder := year % step; remainder != 0 {
			year += step - remainder
		}
		for anchor.Year()+year <= 9999 {
			day := time.Date(anchor.Year()+year, anchor.Month(), anchor.Day(), 12, 0, 0, 0, location)
			if day.Month() == anchor.Month() {
				if value := candidate(day); value != nil {
					return value, nil
				}
			}
			year += step
		}
	}
	return nil, nil
}

func FirstFire(r Reminder, now time.Time) (*time.Time, error) {
	if r.Repeat != "none" {
		return NextFire(r, now.Add(-time.Second))
	}
	location, err := time.LoadLocation(r.Timezone)
	if err != nil {
		return nil, err
	}
	date, err := time.Parse("2006-01-02", r.Date)
	if err != nil {
		return nil, err
	}
	clock, err := time.Parse("15:04", r.Time)
	if err != nil {
		return nil, err
	}
	value := localTime(date.Year(), date.Month(), date.Day(), clock.Hour(), clock.Minute(), location)
	return &value, nil
}
