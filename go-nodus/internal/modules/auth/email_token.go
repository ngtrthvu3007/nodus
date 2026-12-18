package auth

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
)

const (
	emailTokenVerify = "verify"
	emailTokenReset  = "reset"
)

var emailTokenLifetimes = map[string]time.Duration{
	emailTokenVerify: 24 * time.Hour,
	emailTokenReset:  time.Hour,
}

// One code for an unknown, expired or used link, so the answer does not tell which tokens ever existed.
var errInvalidEmailToken = httpx.NewError(http.StatusBadRequest, "invalid_token", "This link is invalid or has expired")

// issueEmailToken makes a one-time link token and ends the user's open ones of the same kind, so only the newest link
// works. Only its SHA-256 is stored.
func issueEmailToken(tx *gorm.DB, userID uuid.UUID, kind string) (string, error) {
	now := time.Now()

	err := tx.Model(&db.EmailToken{}).
		Where("user_id = ? AND kind = ? AND used_at IS NULL", userID, kind).
		Update("used_at", now).Error
	if err != nil {
		return "", err
	}

	token := generateSecret()
	record := db.EmailToken{
		UserID:    userID,
		Kind:      kind,
		TokenHash: hashSecret(token),
		ExpiresAt: now.Add(emailTokenLifetimes[kind]),
	}

	err = tx.Create(&record).Error
	if err != nil {
		return "", err
	}

	return token, nil
}

// useEmailToken marks the token used and returns its user. One conditional UPDATE checks and marks it: of two
// requests with the same link, the second waits for the first's row lock, then matches nothing.
func useEmailToken(tx *gorm.DB, token string, kind string) (uuid.UUID, error) {
	tokenHash := hashSecret(token)
	now := time.Now()

	result := tx.Model(&db.EmailToken{}).
		Where("token_hash = ? AND kind = ? AND used_at IS NULL AND expires_at > ?", tokenHash, kind, now).
		Update("used_at", now)
	if result.Error != nil {
		return uuid.Nil, result.Error
	}

	if result.RowsAffected == 0 {
		return uuid.Nil, errInvalidEmailToken
	}

	var record db.EmailToken
	err := tx.Select("user_id").Where("token_hash = ?", tokenHash).Take(&record).Error
	if err != nil {
		return uuid.Nil, err
	}

	return record.UserID, nil
}
