package utils

import (
	"unicode"
)

func ValidatePassword(password string) (bool, string) {
	if len(password) < 8 {
		return false, "password must be at least 8 characters"
	}
	if len(password) > 72 { // bcrypt max
		return false, "password must be less than 72 characters"
	}

	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasNumber = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}

	if!hasUpper {
		return false, "password must contain at least 1 uppercase letter"
	}
	if!hasLower {
		return false, "password must contain at least 1 lowercase letter"
	}
	if!hasNumber {
		return false, "password must contain at least 1 number"
	}
	if!hasSpecial {
		return false, "password must contain at least 1 special character @$!%*?&"
	}

	return true, "valid"
}