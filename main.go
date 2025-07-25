package main

import "fmt"

import (
	"github.com/benjosiah/godator/validator"
)

func main() {
	fmt.Println("Validator package is ready to use!")

	string := "Hello, World!"
	fmt.Println("MinLength:", validator.MinLength(string, 5))
	fmt.Println("MaxLength:", validator.MaxLength(string, 20))
	fmt.Println("IsValidDate:", validator.IsValidDate("2023-10-01", "2006-01-02"))
	fmt.Println("IsEmail:", validator.IsEmail("example@test.com"))
	fmt.Println("IsEmailDomain:", validator.IsEmailDomain("example@test.com", "test.com"))
	fmt.Println("HasMXRecord:", validator.HasMXRecord("benjoosiah90@gmail.com"))
	fmt.Println("IsCompanyEmail:", validator.IsNotPersonalEmail("ben.josiah@temsconsu.com"))
	fmt.Println("IsOverXYearsOld:", validator.IsOverXYearsOld("2000-01-01", 20, "2006-01-02"))
	fmt.Println("IsFutureDate:", validator.IsFutureDate("2025-01-01", "2006-01-02"))
	fmt.Println("IsPastDate:", validator.IsPastDate("2020-01-01", "2006-01-02"))
	fmt.Println("IsDateInRange:", validator.IsDateInRange("2023-10-01", "2023-01-01", "2023-12-31", "2006-01-02"))
	fmt.Println("IsLeapYear:", validator.IsLeapYear(2020))
	fmt.Println("IsValidDateFormat:", validator.IsValidDateFormat("2023-10-01", "2006-01-02"))
	fmt.Println("IsWeekend:", validator.IsWeekend("2023-10-01", "2006-01-02"))
	fmt.Println("IsValidTime:", validator.IsValidTime("15:04", "15:04"))
	fmt.Println("IsTimeInRange:", validator.IsTimeInRange("14:00", "13:00", "15:00", "15:04"))


}