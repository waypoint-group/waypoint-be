package workspace

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/waypoint-group/waypoint-be/internal/text"
)

const (
	MinWorkspaceNameLength = 1
	MaxWorkspaceNameLength = 32
)

type WorkspaceName struct {
	value text.Text
}

func ParseWorkspaceName(s string) (WorkspaceName, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < MinWorkspaceNameLength || n > MaxWorkspaceNameLength {
		return WorkspaceName{}, ErrInvalidWorkspaceName
	}

	value, err := text.Parse(s)
	if err != nil {
		return WorkspaceName{}, err
	}

	return WorkspaceName{value: value}, nil
}

func (w WorkspaceName) String() string { return w.value.String() }

type CreateWorkspaceRequest struct {
	WorkspaceName string
	By            uuid.UUID
}

type ReadWorkspaceRequest struct {
	WorkspaceID uuid.UUID
	By          uuid.UUID
}

type AddWorkspaceMemberRequest struct {
	WorkspaceID uuid.UUID
	NewMemberID uuid.UUID
	By          uuid.UUID
}

type RemoveWorkspaceMemberRequest struct {
	WorkspaceID uuid.UUID
	MemberID    uuid.UUID
	By          uuid.UUID
}

type DeleteWorkspaceRequest struct {
	WorkspaceID uuid.UUID
	By          uuid.UUID
}

type Workspace struct {
	ID        uuid.UUID
	Name      WorkspaceName
	Members   []WorkspaceMemberSummary
	CreatedAt time.Time
}
