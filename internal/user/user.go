package user

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/waypoint-group/waypoint-be/internal/text"
)

const (
	MinUserNameLength    = 3
	MaxUserNameLength    = 16
	MinDisplayNameLength = 1
	MaxDisplayNameLength = 32
)

type UserCredentials struct {
	Email, UserName, DisplayName string
	Identity                     ExternalIdentity
}

type UserProfile struct {
	User                 User
	WorkspaceMemberships []WorkspaceMembership
}

type User struct {
	ID          uuid.UUID
	Email       Email
	UserName    Username
	DisplayName DisplayName
	CreatedAt   time.Time
}

type WorkspaceMembership struct {
	WorkspaceID   uuid.UUID
	WorkspaceName string
}

type UserDeletionRequest struct{ UserID, ActorID uuid.UUID }

type Email struct{ value text.Text }

func ParseEmail(s string) (Email, error) {
	s = strings.TrimSpace(s)
	address, err := mail.ParseAddress(s)
	if err != nil || address.Name != "" || address.Address != s {
		return Email{}, ErrInvalidEmail
	}
	at := strings.LastIndexByte(s, '@')
	if at <= 0 || at == len(s)-1 {
		return Email{}, ErrInvalidEmail
	}
	s = s[:at+1] + strings.ToLower(s[at+1:])
	value, err := text.Parse(s)
	if err != nil {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: value}, nil
}

func (v Email) String() string { return v.value.String() }

type Username struct{ value text.Text }

func ParseUsername(s string) (Username, error) {
	s = strings.TrimSpace(s)
	if len(s) < MinUserNameLength || len(s) > MaxUserNameLength {
		return Username{}, ErrInvalidUserName
	}
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && (i <= 0 || (c != '_' && c != '-')) {
			return Username{}, ErrInvalidUserName
		}
	}
	s = strings.ToLower(s)
	value, err := text.Parse(s)
	if err != nil {
		return Username{}, ErrInvalidUserName
	}
	return Username{value: value}, nil
}

func (v Username) String() string { return v.value.String() }

type DisplayName struct{ value text.Text }

func ParseDisplayName(s string) (DisplayName, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < MinDisplayNameLength || n > MaxDisplayNameLength {
		return DisplayName{}, ErrInvalidDisplayName
	}
	value, err := text.Parse(s)
	if err != nil {
		return DisplayName{}, ErrInvalidDisplayName
	}
	return DisplayName{value: value}, nil
}

func (v DisplayName) String() string { return v.value.String() }
