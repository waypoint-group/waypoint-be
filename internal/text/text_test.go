package text_test

import (
	"errors"
	"testing"

	"github.com/waypoint-group/waypoint-be/internal/text"
)

func TestParseAcceptsEmpty(t *testing.T) {
	want := ""
	got, err := text.Parse(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParsePreservesASCII(t *testing.T) {
	want := "hello"
	got, err := text.Parse(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParsePreservesUnicodeAndWhitespace(t *testing.T) {
	want := " 界\t\n"
	got, err := text.Parse(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseAcceptsReplacementRune(t *testing.T) {
	want := "\uFFFD"
	got, err := text.Parse(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParsePreservesCombiningCharacters(t *testing.T) {
	want := "e\u0301"
	got, err := text.Parse(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseRejectsInvalidUTF8Byte(t *testing.T) {
	got, err := text.Parse("\xff")
	if !errors.Is(err, text.ErrInvalid) || got.String() != "" {
		t.Fatalf("got %q, %v; want empty value and ErrInvalid", got.String(), err)
	}
}

func TestParseRejectsTruncatedUTF8(t *testing.T) {
	got, err := text.Parse("\xc3")
	if !errors.Is(err, text.ErrInvalid) || got.String() != "" {
		t.Fatalf("got %q, %v; want empty value and ErrInvalid", got.String(), err)
	}
}

func TestParseRejectsOverlongUTF8(t *testing.T) {
	got, err := text.Parse("\xc0\x80")
	if !errors.Is(err, text.ErrInvalid) || got.String() != "" {
		t.Fatalf("got %q, %v; want empty value and ErrInvalid", got.String(), err)
	}
}

func TestParseRejectsUTF8Surrogate(t *testing.T) {
	got, err := text.Parse("\xed\xa0\x80")
	if !errors.Is(err, text.ErrInvalid) || got.String() != "" {
		t.Fatalf("got %q, %v; want empty value and ErrInvalid", got.String(), err)
	}
}

func TestTextZeroValueIsEmpty(t *testing.T) {
	var zero text.Text
	if zero.String() != "" {
		t.Fatal("zero value must be empty text")
	}
}
