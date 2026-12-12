package user

import (
	"strings"

	"github.com/waypoint-group/waypoint-be/internal/text"
)

type ExternalIdentity struct{ issuer, subject text.Text }

func NewExternalIdentity(issuer, subject string) (ExternalIdentity, error) {
	issuerText, err := text.Parse(issuer)
	if err != nil {
		return ExternalIdentity{}, ErrInvalidIdentity
	}
	subjectText, err := text.Parse(subject)
	if err != nil {
		return ExternalIdentity{}, ErrInvalidIdentity
	}
	if strings.TrimSpace(issuer) == "" ||
		strings.TrimSpace(subject) == "" {
		return ExternalIdentity{}, ErrInvalidIdentity
	}
	return ExternalIdentity{issuer: issuerText, subject: subjectText}, nil
}

func (i ExternalIdentity) Issuer() string  { return i.issuer.String() }
func (i ExternalIdentity) Subject() string { return i.subject.String() }

func (i ExternalIdentity) Valid() bool { return i.issuer.String() != "" && i.subject.String() != "" }
