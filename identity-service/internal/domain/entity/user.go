package entity

import (
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	Phone        *string
	PasswordHash string
	FirstName    string
	LastName     string
	CreatedAt    time.Time
}

type UserAddress struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	City      string
	Address   string
	IsDefault bool
}

type ProfilePatch struct {
	FirstName *string
	LastName  *string
}

type AddressPatch struct {
	City        *string
	Address     *string
	MakeDefault bool
}

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

func NormalizePhone(phone *string) (*string, bool) {
	if phone == nil {
		return nil, true
	}
	value := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(*phone))
	if value == "" {
		return nil, true
	}
	return &value, phonePattern.MatchString(value)
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func IsValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return len(email) <= 254 && err == nil && address.Address == email
}
