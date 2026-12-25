package auth

import (
	"fmt"
	"regexp"
	"unicode"
	"unicode/utf8"

	"github.com/nastisot/document-cache-service/internal/domain"
)

var loginPattern = regexp.MustCompile(`^[a-zA-Z0-9]{8,64}$`)

func validateLogin(login string) error {
	if !loginPattern.MatchString(login) {
		return fmt.Errorf("%w: login must contain 8-64 Latin letters or digits", domain.ErrInvalidInput)
	}

	return nil
}

func validatePassword(password string) error {
	if !utf8.ValidString(password) {
		return fmt.Errorf("%w: invalid password encoding", domain.ErrInvalidInput)
	}
	length := utf8.RuneCountInString(password)

	if length < 8 || length > 128 {
		return fmt.Errorf("%w: password must contain 8-128 characters", domain.ErrInvalidInput)
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool

	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}

	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return fmt.Errorf("%w: password must contain uppercase and lowercase letters, a digit and a special character", domain.ErrInvalidInput)
	}

	return nil
}
