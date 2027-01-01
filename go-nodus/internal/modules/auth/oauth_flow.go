package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"go-nodus/internal/httpx"
)

const (
	oauthFlowLifetime = 10 * time.Minute

	// The purpose is part of the signature, so one kind of cookie cannot be used as the other.
	flowCookiePurpose   = "flow"
	reauthCookiePurpose = "reauth"

	flowSignIn = "sign_in"
	flowLink   = "link"
	flowReauth = "reauth"
)

var errInvalidState = httpx.NewError(http.StatusBadRequest, "invalid_state", "Sign-in expired, try again")

// oauthFlow is one trip to a provider and back. It lives in a signed cookie: without the signature, a user could
// write a link flow themselves and skip the re-authentication of the link route.
type oauthFlow struct {
	Provider    string `json:"provider"`
	Kind        string `json:"kind"`
	State       string `json:"state"`
	Nonce       string `json:"nonce"`
	Verifier    string `json:"verifier"`
	RedirectURL string `json:"redirectUrl"`
	// UserID is the account that started a link or reauth flow.
	UserID    uuid.UUID `json:"userId"`
	ExpiresAt int64     `json:"expiresAt"`
}

// parseFlowCookie returns errInvalidState for a cookie that is missing, changed, expired, or from another flow.
func parseFlowCookie(cookie string, key []byte, providerName string, state string, now time.Time) (oauthFlow, error) {
	var flow oauthFlow
	if !parseSignedCookie(cookie, flowCookiePurpose, key, &flow) {
		return oauthFlow{}, errInvalidState
	}

	isSameState := subtle.ConstantTimeCompare([]byte(flow.State), []byte(state)) == 1
	if !isSameState || flow.Provider != providerName || now.Unix() >= flow.ExpiresAt {
		return oauthFlow{}, errInvalidState
	}

	return flow, nil
}

func buildSignedCookie(value any, purpose string, key []byte) (string, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}

	encoded := base64.RawURLEncoding.EncodeToString(payload)

	return encoded + "." + signCookie(encoded, purpose, key), nil
}

// parseSignedCookie fills value only when the signature is right.
func parseSignedCookie(cookie string, purpose string, key []byte, value any) bool {
	encoded, signature, _ := strings.Cut(cookie, ".")
	if !hmac.Equal([]byte(signature), []byte(signCookie(encoded, purpose, key))) {
		return false
	}

	payload, err := base64.RawURLEncoding.DecodeString(encoded)

	return err == nil && json.Unmarshal(payload, value) == nil
}

func signCookie(encoded string, purpose string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(purpose + "." + encoded))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// buildCodeChallenge is the S256 challenge of PKCE (RFC 7636).
func buildCodeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
