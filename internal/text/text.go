// Package text provides immutable UTF-8 text.
package text

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalid = errors.New("text must be valid UTF-8")

// Text contains valid UTF-8. Its zero value is empty text.
// Use Parse to construct a value from an untrusted string.
type Text struct{ value string }

// Parse validates s without normalizing or otherwise changing its contents.
func Parse(s string) (Text, error) {
	if !utf8.ValidString(s) {
		return Text{}, ErrInvalid
	}
	return Text{value: s}, nil
}

func (t Text) String() string { return t.value }
