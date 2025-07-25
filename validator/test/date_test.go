package validator_test 

import (
	"testing"
	"github.com/benjosiah/godator/validator"
)	

func TestIsValidDate(t *testing.T) {
	tests := []struct {
		dateStr string
		layout  string
		valid   bool
	}{
		{"2023-10-01", "2006-01-02", true},
		{"2023/10/01", "2006-01-02", false},
		{"01-10-2023", "02-01-2006", true},
		{"2023-02-29", "2006-01-02", false}, // Not a leap year
	}

	for _, test := range tests {
		if got := validator.IsValidDate(test.dateStr, test.layout); got != test.valid {
			t.Errorf("IsValidDate(%q, %q) = %v; want %v", test.dateStr, test.layout, got, test.valid)
		}
	}
}

func TestIsOverXYearsOld(t *testing.T) {
	tests := []struct {
		dateStr string
		years   int
		layout  string
		valid   bool
	}{
		{"2000-01-01", 20, "2006-01-02", true},
		{"2010-01-01", 20, "2006-01-02", false},
		{"2023-10-01", 0, "2006-01-02", true},
	}

	for _, test := range tests {
		if got := validator.IsOverXYearsOld(test.dateStr, test.years, test.layout); got != test.valid {
			t.Errorf("IsOverXYearsOld(%q, %d, %q) = %v; want %v", test.dateStr, test.years, test.layout, got, test.valid)
		}
	}
}
func TestIsFutureDate(t *testing.T) {
	tests := []struct {
		dateStr string
		layout  string
		valid   bool
	}{
		{"2027-01-01", "2006-01-02", true},
		{"2020-01-01", "2006-01-02", false},
		{"2023-10-01", "2006-01-02", false}, // Assuming current date is before this
	}

	for _, test := range tests {
		if got := validator.IsFutureDate(test.dateStr, test.layout); got != test.valid {
			t.Errorf("IsFutureDate(%q, %q) = %v; want %v", test.dateStr, test.layout, got, test.valid)
		}
	}
}

func TestIsPastDate(t *testing.T) {
	tests := []struct {
		dateStr string
		layout  string
		valid   bool
	}{
		{"2020-01-01", "2006-01-02", true},
		{"2027-01-01", "2006-01-02", false},
		{"2023-10-01", "2006-01-02", true}, // Assuming current date is after this
	}

	for _, test := range tests {
		if got := validator.IsPastDate(test.dateStr, test.layout); got != test.valid {
			t.Errorf("IsPastDate(%q, %q) = %v; want %v", test.dateStr, test.layout, got, test.valid)
		}
	}
}

func TestIsDateInRange(t *testing.T) {
	tests := []struct {
		dateStr string
		startStr string
		endStr   string
		layout   string
		valid    bool
	}{
		{"2023-10-01", "2023-01-01", "2023-12-31", "2006-01-02", true},
		{"2022-10-01", "2023-01-01", "2023-12-31", "2006-01-02", false},
		{"2024-01-01", "2023-01-01", "2023-12-31", "2006-01-02", false},
	}

	for _, test := range tests {
		if got := validator.IsDateInRange(test.dateStr, test.startStr, test.endStr, test.layout); got != test.valid {
			t.Errorf("IsDateInRange(%q, %q, %q, %q) = %v; want %v", test.dateStr, test.startStr, test.endStr, test.layout, got, test.valid)
		}
	}
}

func TestIsLeapYear(t *testing.T) {
	tests := []struct {
		year  int
		valid bool
	}{
		{2020, true},
		{2021, false},
		{2000, true}, // 2000 is a leap year
		{1900, false}, // 1900 is not a leap year
	}

	for _, test := range tests {
		if got := validator.IsLeapYear(test.year); got != test.valid {
			t.Errorf("IsLeapYear(%d) = %v; want %v", test.year, got, test.valid)
		}
	}
}

func TestIsValidDateFormat(t *testing.T) {
	tests := []struct {
		dateStr string
		layout  string
		valid   bool
	}{
		{"2023-10-01", "2006-01-02", true},
		{"2023/10/01", "2006-01-02", false},
		{"01-10-2023", "02-01-2006", true},
		{"2023-02-29", "2006-01-02", false}, // Not a leap year
	}

	for _, test := range tests {
		if got := validator.IsValidDateFormat(test.dateStr, test.layout); got != test.valid {
			t.Errorf("IsValidDateFormat(%q, %q) = %v; want %v", test.dateStr, test.layout, got, test.valid)
		}
	}
}

