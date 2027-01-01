package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
)

// reauthLifetime is how long signing in again at a provider stands in for the password.
const reauthLifetime = 10 * time.Minute

var (
	errPasswordRequired = httpx.NewError(http.StatusBadRequest, "invalid_params", "Password is required")
	errReauthRequired   = httpx.NewError(
		http.StatusForbidden,
		"reauth_required",
		"Sign in again with a linked provider to continue",
	)
)

// sessionCaller is the signed-in user of a sensitive change. reauthCookie proves they just signed in again at a
// provider; it only counts for an account without a password.
type sessionCaller struct {
	userID       uuid.UUID
	sessionID    uuid.UUID
	reauthCookie string
}

// reauthProof belongs to one session, so it ends with it.
type reauthProof struct {
	UserID    uuid.UUID `json:"userId"`
	SessionID uuid.UUID `json:"sessionId"`
	ExpiresAt int64     `json:"expiresAt"`
}

// reauthenticate runs before a sensitive change: the password again, with a limit on how often it can be tried, or
// a recent sign-in at a linked provider when the account has no password.
func (service *Service) reauthenticate(ctx context.Context, caller sessionCaller, password string) error {
	user, err := httpx.FindByID[db.User](service.db.WithContext(ctx), caller.userID, errUnauthenticated)
	if err != nil {
		return err
	}

	if user.PasswordHash == nil {
		return service.checkReauthProof(caller, time.Now())
	}

	if password == "" {
		return errPasswordRequired
	}

	limitKey := caller.userID.String()
	if !service.limiters.ReauthPerUser.Attempt(limitKey) {
		return httpx.ErrRateLimited
	}

	ok, err := service.hasher.verify(ctx, normalizePassword(password), *user.PasswordHash)
	if err != nil {
		return err
	}

	// 403, not 401, so the frontend does not take it for an ended session.
	if !ok {
		return errInvalidPassword
	}

	service.limiters.ReauthPerUser.Reset(limitKey)

	return nil
}

func (service *Service) checkReauthProof(caller sessionCaller, now time.Time) error {
	var proof reauthProof
	isSigned := parseSignedCookie(caller.reauthCookie, reauthCookiePurpose, service.cookieKey, &proof)

	isValid := isSigned &&
		proof.UserID == caller.userID &&
		proof.SessionID == caller.sessionID &&
		now.Unix() < proof.ExpiresAt
	if !isValid {
		return errReauthRequired
	}

	return nil
}
