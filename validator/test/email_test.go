package validator_test

import (
	"testing"
	"github.com/benjosiah/godator/validator"
)

func TestIsEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"user@example.com", true},
		{"user.name+tag@example.co.uk", true},
		{"invalid-email", false},
		{"@no-user.com", false},
		{"user@.nodomain", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := validator.IsEmail(tt.email); got != tt.valid {
			t.Errorf("IsEmail(%q) = %v; want %v", tt.email, got, tt.valid)
		}
	}
}

func TestIsEmailDomain(t *testing.T) {
	tests := []struct {
		email  string
		domain string
		valid  bool
	}{
		{"user@example.com", "example.com", true},
		{"user@sub.example.com", "example.com", true},
		{"user@example.org", "example.com", false},
		{"invalid-email", "example.com", false},
	}

	for _, tt := range tests {
		if got := validator.IsEmailDomain(tt.email, tt.domain); got != tt.valid {
			t.Errorf("IsEmailDomain(%q, %q) = %v; want %v", tt.email, tt.domain, got, tt.valid)
		}
	}
}

func TestIsCompanyEmail(t *testing.T) {
	tests := []struct {
		email  string
		domain string
		valid  bool
	}{
		{"user@company.com", "company.com", true},
		{"user@Company.com", "company.com", false}, // case-insensitive
		{"user@gmail.com", "company.com", false},
		{"invalid-email", "company.com", false},
	}

	for _, tt := range tests {
		if got := validator.IsCompanyEmail(tt.email, tt.domain); got != tt.valid {
			t.Errorf("IsCompanyEmail(%q, %q) = %v; want %v", tt.email, tt.domain, got, tt.valid)
		}
	}
}

func TestIsNotPersonalEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"user@gmail.com", false},
		{"someone@yahoo.com", false},
		{"dev@hotmail.com", false},
		{"mark@outlook.com", false},
		{"employee@mycompany.com", true},
		{"admin@anotherdomain.org", true},
	}

	for _, tt := range tests {
		if got := validator.IsNotPersonalEmail(tt.email); got != tt.valid {
			t.Errorf("IsNotPersonalEmail(%q) = %v; want %v", tt.email, got, tt.valid)
		}
	}
}

func TestHasMXRecord(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"test@gmail.com", true},
		{"nobody@outlook.com", true},
		{"test@nonexistentdomain1234567890.com", false},
		{"invalid-email", false},
	}

	for _, tt := range tests {
		got := validator.HasMXRecord(tt.email)
		if got != tt.valid {
			t.Errorf("HasMXRecord(%q) = %v; want %v", tt.email, got, tt.valid)
		}
	}
}
