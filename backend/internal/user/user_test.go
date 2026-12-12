package user

import (
	"errors"
	"strings"
	"testing"
)

func TestParseUsernameRejectsTooShort(t *testing.T) {
	_, err := ParseUsername(strings.Repeat("a", MinUserNameLength-1))
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsTooLong(t *testing.T) {
	_, err := ParseUsername(strings.Repeat("a", MaxUserNameLength+1))
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsLeadingUnderscore(t *testing.T) {
	_, err := ParseUsername("_abc")
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsLeadingHyphen(t *testing.T) {
	_, err := ParseUsername("-abc")
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsDot(t *testing.T) {
	_, err := ParseUsername("a.b")
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsInternalSpace(t *testing.T) {
	_, err := ParseUsername("a b")
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameRejectsNonASCII(t *testing.T) {
	_, err := ParseUsername("àbc")
	if !errors.Is(err, ErrInvalidUserName) {
		t.Fatalf("expected ErrInvalidUserName, got %v", err)
	}
}

func TestParseUsernameAcceptsMinimumLength(t *testing.T) {
	got, err := ParseUsername(strings.Repeat("a", MinUserNameLength))
	want := strings.Repeat("a", MinUserNameLength)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseUsernameAcceptsInternalSeparatorsAndDigits(t *testing.T) {
	got, err := ParseUsername("a_b-1")
	want := "a_b-1"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseUsernameAcceptsMaximumLength(t *testing.T) {
	got, err := ParseUsername(strings.Repeat("a", MaxUserNameLength))
	want := strings.Repeat("a", MaxUserNameLength)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseUsernameTrimsWhitespace(t *testing.T) {
	got, err := ParseUsername("  ada-1  ")
	want := "ada-1"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseUsernameLowercasesLetters(t *testing.T) {
	got, err := ParseUsername("AdA-1")
	want := "ada-1"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseEmailRejectsEmpty(t *testing.T) {
	_, err := ParseEmail("")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestParseEmailRejectsMissingDomain(t *testing.T) {
	_, err := ParseEmail("ada")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestParseEmailRejectsDisplayName(t *testing.T) {
	_, err := ParseEmail("Ada <ada@example.com>")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestParseEmailRejectsAngleBrackets(t *testing.T) {
	_, err := ParseEmail("<ada@example.com>")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestParseEmailRejectsComment(t *testing.T) {
	_, err := ParseEmail("ada@example.com (Ada)")
	if !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestParseEmailTrimsWhitespace(t *testing.T) {
	got, err := ParseEmail(" Ada@example.com ")
	want := "Ada@example.com"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseEmailLowercasesDomainOnly(t *testing.T) {
	got, err := ParseEmail("Ada@EXAMPLE.COM")
	want := "Ada@example.com"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseDisplayNameRejectsEmpty(t *testing.T) {
	_, err := ParseDisplayName("")
	if !errors.Is(err, ErrInvalidDisplayName) {
		t.Fatalf("expected ErrInvalidDisplayName, got %v", err)
	}
}

func TestParseDisplayNameRejectsWhitespaceOnly(t *testing.T) {
	_, err := ParseDisplayName(" \t\n")
	if !errors.Is(err, ErrInvalidDisplayName) {
		t.Fatalf("expected ErrInvalidDisplayName, got %v", err)
	}
}

func TestParseDisplayNameRejectsTooManyRunes(t *testing.T) {
	_, err := ParseDisplayName(strings.Repeat("界", MaxDisplayNameLength+1))
	if !errors.Is(err, ErrInvalidDisplayName) {
		t.Fatalf("expected ErrInvalidDisplayName, got %v", err)
	}
}

func TestParseDisplayNameAcceptsMaximumRuneCount(t *testing.T) {
	got, err := ParseDisplayName(strings.Repeat("界", MaxDisplayNameLength))
	want := strings.Repeat("界", MaxDisplayNameLength)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseDisplayNameTrimsWhitespace(t *testing.T) {
	got, err := ParseDisplayName(" Ada ")
	want := "Ada"
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}
