// Package db holds the GORM models, the single source of the schema (Atlas generates migrations from them).
package db

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Workspace owns every folder and doc; deleting it deletes them too (their foreign keys cascade).
// PersonalForUserID marks the Personal workspace made at register, and whose it is: it cannot be deleted or shared.
type Workspace struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name              string     `gorm:"not null"`
	PersonalForUserID *uuid.UUID `gorm:"type:uuid;uniqueIndex"`
	CreatedAt         time.Time  `gorm:"not null;default:now()"`

	// Relations only declare foreign keys for Atlas.
	PersonalForUser *User `gorm:"foreignKey:PersonalForUserID;constraint:OnDelete:CASCADE"`
}

// Folder holds docs and other folders. ParentFolderID nil = root.
type Folder struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WorkspaceID    uuid.UUID  `gorm:"type:uuid;not null;index:idx_folders_position,priority:1"`
	ParentFolderID *uuid.UUID `gorm:"type:uuid;index:idx_folders_position,priority:2"`
	Name           string     `gorm:"not null"`
	Description    string     `gorm:"not null;default:''"`
	Position       int64      `gorm:"not null;index:idx_folders_position,priority:3"`
	CreatedAt      time.Time  `gorm:"not null;default:now()"`
	UpdatedAt      time.Time  `gorm:"not null;default:now()"`

	// Relations only declare foreign keys for Atlas.
	Workspace    *Workspace `gorm:"constraint:OnDelete:CASCADE"`
	ParentFolder *Folder    `gorm:"constraint:OnDelete:CASCADE"`
}

// Doc sits at the root, in a folder (FolderID) or in another doc (ParentDocID); never both.
// The migration adds the CHECK and the case-insensitive unique title index by hand.
type Doc struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WorkspaceID uuid.UUID      `gorm:"type:uuid;not null;index:idx_docs_folder_position,priority:1;index:idx_docs_parent_position,priority:1"`
	FolderID    *uuid.UUID     `gorm:"type:uuid;index:idx_docs_folder_position,priority:2"`
	ParentDocID *uuid.UUID     `gorm:"type:uuid;index:idx_docs_parent_position,priority:2"`
	Title       string         `gorm:"not null"`
	Content     string         `gorm:"not null;default:''"`
	Version     int            `gorm:"not null;default:1"`
	Position    int64          `gorm:"not null;index:idx_docs_folder_position,priority:3;index:idx_docs_parent_position,priority:3"`
	CreatedAt   time.Time      `gorm:"not null;default:now()"`
	UpdatedAt   time.Time      `gorm:"not null;default:now()"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	// Relations only declare foreign keys for Atlas.
	Workspace *Workspace `gorm:"constraint:OnDelete:CASCADE"`
	Folder    *Folder    `gorm:"constraint:OnDelete:CASCADE"`
	ParentDoc *Doc       `gorm:"constraint:OnDelete:CASCADE"`
}

// DocLink is a [[wiki-link]] in a doc's content, rebuilt for the whole workspace on every write.
// TargetDocID nil = broken link (no doc matches TargetRef yet).
// The migration adds the unique (source_doc_id, lower(target_ref)) index by hand.
type DocLink struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SourceDocID uuid.UUID  `gorm:"type:uuid;not null"`
	TargetRef   string     `gorm:"not null"`
	TargetDocID *uuid.UUID `gorm:"type:uuid;index"`
	CreatedAt   time.Time  `gorm:"not null;default:now()"`

	SourceDoc *Doc `gorm:"foreignKey:SourceDocID;constraint:OnDelete:CASCADE"`
	TargetDoc *Doc `gorm:"foreignKey:TargetDocID;constraint:OnDelete:SET NULL"`
}

// User is an account. The app stores Email trimmed and lowercased, so a plain unique index is enough.
// PasswordHash is nil for an account that only signs in with OAuth.
type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email           string    `gorm:"not null;uniqueIndex"`
	PasswordHash    *string
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time `gorm:"not null;default:now()"`
	UpdatedAt       time.Time `gorm:"not null;default:now()"`
}

// WorkspaceMember gives a user a role in a workspace. The migration adds the CHECK on role by hand.
type WorkspaceMember struct {
	WorkspaceID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;index"`
	Role        string    `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`

	// Relations only declare foreign keys for Atlas.
	Workspace *Workspace `gorm:"constraint:OnDelete:CASCADE"`
	User      *User      `gorm:"constraint:OnDelete:CASCADE"`
}

// Session is a browser sign-in; only the SHA-256 of the cookie value is stored.
// It ends 14 days after LastUsedAt or at ExpiresAt, whichever comes first.
type Session struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index"`
	TokenHash  string    `gorm:"not null;uniqueIndex"`
	UserAgent  string    `gorm:"not null;default:''"`
	IP         string    `gorm:"not null;default:''"`
	CreatedAt  time.Time `gorm:"not null;default:now()"`
	LastUsedAt time.Time `gorm:"not null;default:now();index"`
	ExpiresAt  time.Time `gorm:"not null;index"`

	User *User `gorm:"constraint:OnDelete:CASCADE"`
}

// UserIdentity is an account at an OAuth provider that signs in to User. ProviderUserID is the provider's stable id
// (GitHub's numeric id, OIDC's sub). Email is the provider's when it was linked, for display; it may be empty.
// A user has at most one account per provider.
// The CHECK on provider is in extra_schema.sql.
type UserIdentity struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_identities_user_provider,priority:1"`
	Provider       string    `gorm:"not null;uniqueIndex:idx_user_identities_provider_user,priority:1;uniqueIndex:idx_user_identities_user_provider,priority:2"`
	ProviderUserID string    `gorm:"not null;uniqueIndex:idx_user_identities_provider_user,priority:2"`
	Email          string    `gorm:"not null"`
	CreatedAt      time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:OnDelete:CASCADE"`
}

// EmailToken is a one-time link sent by email (verify the email, reset the password); only its SHA-256 is stored.
// The migration adds the CHECK on kind by hand.
type EmailToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Kind      string    `gorm:"not null"`
	TokenHash string    `gorm:"not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:OnDelete:CASCADE"`
}

// PersonalAccessToken lets a tool outside the browser call the API; only the SHA-256 of the token is stored.
// The migration adds the CHECK on scope by hand.
type PersonalAccessToken struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index"`
	Name       string    `gorm:"not null"`
	TokenHash  string    `gorm:"not null;uniqueIndex"`
	Scope      string    `gorm:"not null"`
	LastUsedAt *time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:OnDelete:CASCADE"`
}
