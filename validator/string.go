package validator

import "strings"
import "regexp"

func MinLength(s string, min int) bool {
    return len(s) >= min
}

func MaxLength(s string, max int) bool {
    return len(s) <= max
}

func IsAlpha(s string) bool {
	return len(s) > 0 && !strings.ContainsAny(s, "0123456789!@#$%^&*()_+[]{}|;':\",.<>?/")
}

func IsAlphanumeric(s string) bool {
	return len(s) > 0 && !strings.ContainsAny(s, "!@#$%^&*()_+[]{}|;':\",.<>?/")
}

func IsNumeric(s string) bool {
	return len(s) > 0 && !strings.ContainsAny(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!@#$%^&*()_+[]{}|;':\",.<>?/")
}
func IsLowercase(s string) bool {
	return len(s) > 0 && s == strings.ToLower(s)
}		
func IsUppercase(s string) bool {
	return len(s) > 0 && s == strings.ToUpper(s)
}

func IsStrongPassword(pw string) bool {
    length := len(pw) >= 8
    upper := regexp.MustCompile(`[A-Z]`).MatchString(pw)
    lower := regexp.MustCompile(`[a-z]`).MatchString(pw)
    digit := regexp.MustCompile(`[0-9]`).MatchString(pw)
    symbol := regexp.MustCompile(`[\W_]`).MatchString(pw)

    return length && upper && lower && digit && symbol
}