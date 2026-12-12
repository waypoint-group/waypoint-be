package workspace

import (
	"errors"
	"strings"
	"testing"

	"github.com/waypoint-group/waypoint-be/internal/text"
)

func TestParseWorkspaceNameRejectsEmpty(t *testing.T) {
	_, err := ParseWorkspaceName("")
	if !errors.Is(err, ErrInvalidWorkspaceName) {
		t.Fatalf("expected ErrInvalidWorkspaceName, got %v", err)
	}
}

func TestParseWorkspaceNameRejectsWhitespaceOnly(t *testing.T) {
	_, err := ParseWorkspaceName(" \t\n")
	if !errors.Is(err, ErrInvalidWorkspaceName) {
		t.Fatalf("expected ErrInvalidWorkspaceName, got %v", err)
	}
}

func TestParseWorkspaceNameRejectsTooManyRunes(t *testing.T) {
	_, err := ParseWorkspaceName(strings.Repeat("界", MaxWorkspaceNameLength+1))
	if !errors.Is(err, ErrInvalidWorkspaceName) {
		t.Fatalf("expected ErrInvalidWorkspaceName, got %v", err)
	}
}

func TestParseWorkspaceNameRejectsInvalidUTF8(t *testing.T) {
	_, err := ParseWorkspaceName("Team\xff")
	if !errors.Is(err, text.ErrInvalid) {
		t.Fatalf("expected text.ErrInvalid, got %v", err)
	}
}

func TestParseWorkspaceNameAcceptsMinimumRuneCount(t *testing.T) {
	got, err := ParseWorkspaceName("界")
	if err != nil || got.String() != "界" {
		t.Fatalf("got %q, %v; want %q", got.String(), err, "界")
	}
}

func TestParseWorkspaceNameAcceptsMaximumRuneCount(t *testing.T) {
	want := strings.Repeat("界", MaxWorkspaceNameLength)
	got, err := ParseWorkspaceName(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseWorkspaceNameCountsAfterTrimming(t *testing.T) {
	want := strings.Repeat("界", MaxWorkspaceNameLength)
	got, err := ParseWorkspaceName(" \t" + want + "\n ")
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseWorkspaceNameTrimsWhitespace(t *testing.T) {
	got, err := ParseWorkspaceName(" \t Engineering \n")
	if err != nil || got.String() != "Engineering" {
		t.Fatalf("got %q, %v; want %q", got.String(), err, "Engineering")
	}
}

func TestParseWorkspaceNamePreservesInternalWhitespaceAndCase(t *testing.T) {
	want := "Team  Alpha\tOps"
	got, err := ParseWorkspaceName(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}

func TestParseWorkspaceNameAcceptsPunctuationAndUnicode(t *testing.T) {
	want := "Équipe / 開発 🚀"
	got, err := ParseWorkspaceName(want)
	if err != nil || got.String() != want {
		t.Fatalf("got %q, %v; want %q", got.String(), err, want)
	}
}
