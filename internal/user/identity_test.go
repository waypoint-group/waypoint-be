package user

import (
	"errors"
	"testing"
)

func TestNewExternalIdentityRejectsEmptyIssuer(t *testing.T) {
	_, err := NewExternalIdentity("", "s")
	if !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("expected ErrInvalidIdentity, got %v", err)
	}
}

func TestNewExternalIdentityRejectsBlankSubject(t *testing.T) {
	_, err := NewExternalIdentity("i", " ")
	if !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("expected ErrInvalidIdentity, got %v", err)
	}
}

func TestNewExternalIdentityPreservesExactValues(t *testing.T) {
	got, err := NewExternalIdentity(" https://IDP.example/ ", " Subject ")
	if err != nil || got.Issuer() != " https://IDP.example/ " || got.Subject() != " Subject " {
		t.Fatalf("identity changed: %v %v", got, err)
	}
}

func TestExternalIdentityZeroValueIsInvalid(t *testing.T) {
	if (ExternalIdentity{}).Valid() {
		t.Fatal("zero identity must be invalid")
	}
}
