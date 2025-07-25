package validator

import (
	"net"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

func IsEmail(email string) bool {
    return emailRegex.MatchString(email)
}

func IsEmailDomain(email, domain string) bool {
	return emailRegex.MatchString(email) && email[len(email)-len(domain):] == domain
}

func HasMXRecord(email string) bool {
	domain := strings.Split(email, "@")
    if len(domain) != 2 {
        return false
    }
    mx, err := net.LookupMX(domain[1])
    return err == nil && len(mx) > 0

}

func IsCompanyEmail(email, companyDomain string) bool {
	if !IsEmail(email) {
		return false
	}
	domain := strings.Split(email, "@")
	if len(domain) != 2 {
		return false
	}
	return strings.EqualFold(domain[1], companyDomain)
}

func IsNotPersonalEmail(email string) bool {
	personalDomains := []string{"gmail.com", "yahoo.com", "hotmail.com", "outlook.com"}
	for _, domain := range personalDomains {
		if strings.HasSuffix(strings.ToLower(email), domain) {
			return false
		}
	}
	return true
}




