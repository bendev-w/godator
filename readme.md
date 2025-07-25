# GoDator - Lightweight Validation Package for Go

GoDator is a lightweight and extensible validation library written in Go, designed for simple and reusable validation logic across strings, emails, and dates. It provides utility functions to help validate user input, enforce business rules, and reduce boilerplate in Go applications.

## ✨ Features
✅ Validate email format and detect personal email providers (e.g., Gmail, Yahoo)

🧠 Check if email domains exist (via MX records)

📅 Validate and compare dates (e.g., future/past, age checks)

🔤 Common string validation helpers (e.g., min/max length, special character checks)

## 📦 Package Structure
- string.go – Common string validation functions

- email.go – Email format, domain, and MX validation

- date.go – Date parsing and logic utilities (age check, future/past validation)

- test/ – Unit tests for all validation functions

## 🔍 Example Usage
```go

    import "github.com/yourusername/godator/validator"

    if validator.IsEmail("user@example.com") {
        fmt.Println("Valid email")
    }

    if validator.IsOverXYearsOld("2000-01-01", 18, "2006-01-02") {
        fmt.Println("User is over 18")
    }

```
## ✅ Tests
This package includes unit tests for each validator. Run tests using:

```bash
    go test ./validator/...
```
