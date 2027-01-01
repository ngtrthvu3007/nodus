package auth

import (
	"time"

	"github.com/google/uuid"
)

type registerRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required"`
}

type verifyEmailRequest struct {
	Token string `json:"token" binding:"required,max=100"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
}

type resetPasswordRequest struct {
	Token    string `json:"token" binding:"required,max=100"`
	Password string `json:"password" binding:"required"`
}

// userResponse is the answer of register and login.
type userResponse struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"emailVerified"`
}

// currentUserResponse is GET /me: the user and the workspaces they belong to.
type currentUserResponse struct {
	ID            uuid.UUID          `json:"id"`
	Email         string             `json:"email"`
	EmailVerified bool               `json:"emailVerified"`
	Workspaces    []WorkspaceSummary `json:"workspaces"`
}

// WorkspaceSummary is a workspace as one of its members sees it; GET /workspaces answers a list of them.
// IsPersonalWorkspace: the owner's Personal workspace, which cannot be deleted or get members.
type WorkspaceSummary struct {
	ID                  uuid.UUID `json:"id"`
	Name                string    `json:"name"`
	Role                string    `json:"role"`
	IsPersonalWorkspace bool      `json:"isPersonal"`
}

// Password is required when the account has one; an account without one signs in again at a provider instead. The same
// holds for linkProviderRequest and unlinkProviderRequest.
type createTokenRequest struct {
	Name     string `json:"name" binding:"required"`
	Scope    string `json:"scope" binding:"required,oneof=docs:read docs:write"`
	Password string `json:"password"`
}

// Redirect is the frontend page to return to, as a full URL; empty is its home page.
type linkProviderRequest struct {
	Password string `json:"password"`
	Redirect string `json:"redirect" binding:"max=2000"`
}

type reauthRequest struct {
	Redirect string `json:"redirect" binding:"max=2000"`
}

// startFlowResponse is the provider page to open in the same browser.
type startFlowResponse struct {
	AuthorizationURL string `json:"authorizationUrl"`
}

type unlinkProviderRequest struct {
	Password string `json:"password"`
}

type signInMethodsResponse struct {
	HasPassword bool               `json:"hasPassword"`
	Providers   []providerResponse `json:"providers"`
}

// providerResponse: Email is the one at the provider when it was linked, which can differ from the account's.
type providerResponse struct {
	Name   string `json:"name"`
	Linked bool   `json:"linked"`
	Email  string `json:"email"`
}

type tokenResponse struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Scope      string     `json:"scope"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

// createdTokenResponse is the only response that holds the token itself.
type createdTokenResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Scope string    `json:"scope"`
	Token string    `json:"token"`
}

// clientInfo is stored with a session so the user can tell their devices apart.
type clientInfo struct {
	IP        string
	UserAgent string
	// The nodus_session cookie the browser already sends, if any: signing in again ends that session.
	previousSessionToken string
}

// signedIn is a new session: the user to answer with and the cookie value to set.
type signedIn struct {
	user         userResponse
	sessionToken string
}
