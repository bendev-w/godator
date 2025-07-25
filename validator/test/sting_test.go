package validator_test

import (
	"testing"
	"github.com/benjosiah/godator/validator"
)

func TestMinLength(t *testing.T) {
	tests := []struct {
		input string
		min   int
		valid bool
	}{
		{"Hello", 3, true},
		{"Hi", 3, false},
		{"", 1, false},
		{"Hello, World!", 5, true},
	}

	for _, test := range tests {
		if got := validator.MinLength(test.input, test.min); got != test.valid {
			t.Errorf("MinLength(%q, %d) = %v; want %v", test.input, test.min, got, test.valid)
		}
	}
}

func TestMaxLength(t *testing.T) {
	tests := []struct {
		input string
		max   int
		valid bool
	}{
		{"Hello", 10, true},
		{"Hello, World!", 10, false},
		{"", 0, true},
		{"GoLang", 6, true},
	}

	for _, test := range tests {
		if got := validator.MaxLength(test.input, test.max); got != test.valid {
			t.Errorf("MaxLength(%q, %d) = %v; want %v", test.input, test.max, got, test.valid)
		}
	}
}

func TestIsAlpha(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"Hello", true},
		{"Hello123", false},
		{"Hello World", false},
		{"", false},
		{"GoLang", true},
	}
	for _, test := range tests {
		if got := validator.IsAlpha(test.input); got != test.valid {
			t.Errorf("IsAlpha(%q) = %v; want %v", test.input, got, test.valid)
		}
	}

}

func TestIsAlphanumeric(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"Hello123", true},
		{"Hello World", false},
		{"", false},
		{"GoLang2023", true},
	}
	for _, test := range tests {
		if got := validator.IsAlphanumeric(test.input); got != test.valid {
			t.Errorf("IsAlphanumeric(%q) = %v; want %v", test.input, got, test.valid)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"12345", true},
		{"123.45", false},
		{"Hello123", false},
		{"", false},
		{"9876543210", true},
	}
	for _, test := range tests {
		if got := validator.IsNumeric(test.input); got != test.valid {
			t.Errorf("IsNumeric(%q) = %v; want %v", test.input, got, test.valid)
		}
	}
}	

func TestIsLowercase(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"hello", true},
		{"Hello", false},
		{"HELLO", false},
		{"", false},
		{"lowercase", true},
	}
	for _, test := range tests {
		if got := validator.IsLowercase(test.input); got != test.valid {
			t.Errorf("IsLowercase(%q) = %v; want %v", test.input, got, test.valid)
		}
	}
}

func TestIsUppercase(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"HELLO", true},
		{"Hello", false},
		{"hello", false},
		{"", false},
		{"UPPERCASE", true},
	}
	for _, test := range tests {
		if got := validator.IsUppercase(test.input); got != test.valid {
			t.Errorf("IsUppercase(%q) = %v; want %v", test.input, got, test.valid)
		}
	}
}

func TestIsStrongPassword(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
	}{
		{"StrongPass1!", true},
		{"weakpass", false},
		{"12345678", false},
		{"Strong1", false},
		{"!@#$%^&*()", false},
		{"ValidPass123!", true},
	}
	for _, test := range tests {
		if got := validator.IsStrongPassword(test.password); got != test.valid {
			t.Errorf("IsStrongPassword(%q) = %v; want %v", test.password, got, test.valid)
		}
	}
}
