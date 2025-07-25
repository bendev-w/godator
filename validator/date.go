package validator

import (
	"fmt"
	"time"
)

func IsValidDate(dateStr, layout string) bool {
    _, err := time.Parse(layout, dateStr)
    return err == nil
}

func IsOverXYearsOld(dateStr string, years int, layout string) bool {
	dob, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}

	threshold := time.Now().AddDate(-years, 0, 0)
	fmt.Println("Threshold date:", threshold)
	fmt.Println("Date of birth:", dob)
	return dob.Before(threshold) || dob.Equal(threshold)
}

func IsFutureDate(dateStr, layout string) bool {
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}
	return date.After(time.Now())
}

func IsPastDate(dateStr, layout string) bool {
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}
	return date.Before(time.Now())
}

func IsDateInRange(dateStr, startStr, endStr, layout string) bool {
	startDate, err := time.Parse(layout, startStr)
	if err != nil {
		return false
	}
	endDate, err := time.Parse(layout, endStr)
	if err != nil {
		return false
	}
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}
	return date.After(startDate) && date.Before(endDate)
}

func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

func IsValidDateFormat(dateStr, layout string) bool {
	_, err := time.Parse(layout, dateStr)
	return err == nil
}

func IsWeekend(dateStr, layout string) bool {
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}
	weekday := date.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

func IsWeekday(dateStr, layout string) bool {
	date, err := time.Parse(layout, dateStr)
	if err != nil {
		return false
	}
	weekday := date.Weekday()
	return weekday != time.Saturday && weekday != time.Sunday
}

func IsValidTime(timeStr, layout string) bool {
	_, err := time.Parse(layout, timeStr)
	return err == nil
}

func IsTimeInRange(timeStr, startStr, endStr, layout string) bool {
	startTime, err := time.Parse(layout, startStr)
	if err != nil {
		return false
	}
	endTime, err := time.Parse(layout, endStr)
	if err != nil {
		return false
	}
	time, err := time.Parse(layout, timeStr)
	if err != nil {
		return false
	}
	return time.After(startTime) && time.Before(endTime)
}