package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
)

// takeLinkToken waits for the next email (sent in the background) and returns the token of its link to path.
func takeLinkToken(t *testing.T, service *Service, path string) string {
	t.Helper()

	sender, _ := service.emails.Sender.(fakeSender)

	select {
	case message := <-sender.messages:
		prefix := testAllowedOrigin + path + "?token="
		start := strings.Index(message.Text, prefix)
		if start < 0 {
			t.Fatalf("email has no link to %s: %q", path, message.Text)
		}

		token, _, _ := strings.Cut(message.Text[start+len(prefix):], "\n")

		return token
	case <-time.After(5 * time.Second):
		t.Fatal("no email was sent")
		return ""
	}
}

// expectNoEmail waits for the work left running after the request (it uses the test's transaction), then checks that
// it sent nothing.
func expectNoEmail(t *testing.T, service *Service) {
	t.Helper()

	service.background.Wait()
	sender, _ := service.emails.Sender.(fakeSender)

	select {
	case message := <-sender.messages:
		t.Fatalf("an email was sent: %q", message.Subject)
	default:
	}
}

func TestVerifyEmail(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	router := newTestRouter(NewHandler(service, testAllowedOrigin))
	ctx := context.Background()

	request := registerRequest{Email: newEmail(), Password: testPassword}
	session, err := service.Register(ctx, request, testClient)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if session.user.EmailVerified {
		t.Fatal("a new account must not be verified")
	}

	token := takeLinkToken(t, service, "/verify-email")
	cookie := sessionCookieName + "=" + session.sessionToken

	recorder := sendRequest(router, http.MethodGet, "/probe", "Cookie", cookie)
	if recorder.Code != http.StatusForbidden || getErrorCode(t, recorder) != "email_not_verified" {
		t.Fatalf("unverified on /probe = %d %q, want 403 email_not_verified", recorder.Code, recorder.Body.String())
	}

	recorder = sendRequest(router, http.MethodGet, "/me", "Cookie", cookie)
	if recorder.Code != http.StatusOK {
		t.Fatalf("unverified on /me = %d, want 200", recorder.Code)
	}

	err = service.VerifyEmail(ctx, verifyEmailRequest{Token: token})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	err = service.VerifyEmail(ctx, verifyEmailRequest{Token: token})
	if !errors.Is(err, errInvalidEmailToken) {
		t.Fatalf("second use = %v, want invalid_token", err)
	}

	recorder = sendRequest(router, http.MethodGet, "/probe", "Cookie", cookie)
	if recorder.Code != http.StatusOK {
		t.Fatalf("verified on /probe = %d, want 200", recorder.Code)
	}

	err = service.ResendVerification(ctx, session.user.ID)
	if !errors.Is(err, errAlreadyVerified) {
		t.Fatalf("resend when verified = %v, want already_verified", err)
	}
}

// Only the newest link works, and an expired one never does.
func TestVerifyLinkEndedByResendOrExpiry(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	user := registerTestUser(t, service, newEmail())
	first := takeLinkToken(t, service, "/verify-email")

	err := service.ResendVerification(ctx, user.ID)
	if err != nil {
		t.Fatalf("resend: %v", err)
	}

	second := takeLinkToken(t, service, "/verify-email")

	err = service.VerifyEmail(ctx, verifyEmailRequest{Token: first})
	if !errors.Is(err, errInvalidEmailToken) {
		t.Fatalf("link before resend = %v, want invalid_token", err)
	}

	service.db.Model(&db.EmailToken{}).
		Where("token_hash = ?", hashSecret(second)).
		Update("expires_at", time.Now().Add(-time.Minute))

	err = service.VerifyEmail(ctx, verifyEmailRequest{Token: second})
	if !errors.Is(err, errInvalidEmailToken) {
		t.Fatalf("expired link = %v, want invalid_token", err)
	}
}

func TestForgotPasswordUnknownEmail(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))

	err := service.ForgotPassword(context.Background(), forgotPasswordRequest{Email: newEmail()}, testClient)
	if err != nil {
		t.Fatalf("unknown email = %v, want the same answer as a known one", err)
	}

	expectNoEmail(t, service)
}

// An account without a password (OAuth only) gets no reset link, with the same answer as any other email.
func TestForgotPasswordWithoutPassword(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	email := newEmail()

	err := service.db.Create(&db.User{Email: email}).Error
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	err = service.ForgotPassword(context.Background(), forgotPasswordRequest{Email: email}, testClient)
	if err != nil {
		t.Fatalf("account without password = %v, want the same answer as any other", err)
	}

	expectNoEmail(t, service)
}

// A reset sets the password, verifies the email, ends every session and revokes every token.
func TestResetPassword(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	email := newEmail()
	user := registerTestUser(t, service, email)
	takeLinkToken(t, service, "/verify-email")

	session, err := login(service, email, testPassword)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	tokenRequest := createTokenRequest{Name: "cli", Scope: ScopeDocsRead, Password: testPassword}

	created, err := service.CreateToken(ctx, sessionCaller{userID: user.ID}, tokenRequest)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	err = service.ForgotPassword(ctx, forgotPasswordRequest{Email: strings.ToUpper(email)}, testClient)
	if err != nil {
		t.Fatalf("forgot: %v", err)
	}

	token := takeLinkToken(t, service, "/reset-password")
	newPassword := "another horse battery staple"

	err = service.ResetPassword(ctx, resetPasswordRequest{Token: token, Password: "short"})
	if !errors.Is(err, errWeakPassword) {
		t.Fatalf("weak password = %v, want invalid_params", err)
	}

	err = service.ResetPassword(ctx, resetPasswordRequest{Token: token, Password: newPassword})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}

	_, err = service.ResolveSession(ctx, session.sessionToken)
	if !errors.Is(err, errUnauthenticated) {
		t.Fatalf("session after reset = %v, want ended", err)
	}

	_, err = service.ResolveToken(ctx, created.Token)
	if !errors.Is(err, errUnauthenticated) {
		t.Fatalf("token after reset = %v, want revoked", err)
	}

	_, err = login(service, email, testPassword)
	if !errors.Is(err, errInvalidCredentials) {
		t.Fatalf("old password = %v, want invalid_credentials", err)
	}

	afterReset, err := login(service, email, newPassword)
	if err != nil {
		t.Fatalf("new password: %v", err)
	}

	if !afterReset.user.EmailVerified {
		t.Fatal("a reset must verify the email")
	}

	err = service.ResetPassword(ctx, resetPasswordRequest{Token: token, Password: newPassword})
	if !errors.Is(err, errInvalidEmailToken) {
		t.Fatalf("second use = %v, want invalid_token", err)
	}
}

// Failed logins counted for the email are forgotten after a reset, so the owner can sign in with the new password.
func TestResetPasswordUnblocksLogin(t *testing.T) {
	service := newTestService(t, newLimiters(2, 100))
	ctx := context.Background()
	email := newEmail()
	registerTestUser(t, service, email)
	takeLinkToken(t, service, "/verify-email")

	for range 2 {
		_, _ = login(service, email, "wrong horse battery staple")
	}

	_, err := login(service, email, testPassword)
	if !errors.Is(err, httpx.ErrRateLimited) {
		t.Fatalf("login past the limit = %v, want rate_limited", err)
	}

	err = service.ForgotPassword(ctx, forgotPasswordRequest{Email: email}, testClient)
	if err != nil {
		t.Fatalf("forgot: %v", err)
	}

	newPassword := "another horse battery staple"
	request := resetPasswordRequest{Token: takeLinkToken(t, service, "/reset-password"), Password: newPassword}

	err = service.ResetPassword(ctx, request)
	if err != nil {
		t.Fatalf("reset: %v", err)
	}

	_, err = login(service, email, newPassword)
	if err != nil {
		t.Fatalf("login after reset = %v, want it to work", err)
	}
}

func TestDeleteEndedEmailTokens(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	registerTestUser(t, service, newEmail())
	token := takeLinkToken(t, service, "/verify-email")

	err := service.VerifyEmail(ctx, verifyEmailRequest{Token: token})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}

	_, err = service.DeleteEndedEmailTokens(ctx)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}

	var left int64
	service.db.Model(&db.EmailToken{}).Where("token_hash = ?", hashSecret(token)).Count(&left)
	if left != 0 {
		t.Fatal("a used link must be deleted")
	}
}
