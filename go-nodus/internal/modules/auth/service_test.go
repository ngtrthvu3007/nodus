package auth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
	"go-nodus/internal/ratelimit"
)

// These tests need a migrated Postgres: TEST_DATABASE_URL=<url> go test ./internal/modules/auth
// Each test runs in a transaction that is rolled back, so nothing is left in the database.

const testPassword = "correct horse battery staple"

var testClient = clientInfo{IP: "203.0.113.7", UserAgent: "auth-test"}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to a migrated database to run this test")
	}

	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}

	// The service's own transactions become savepoints inside this one.
	tx := database.Begin()
	t.Cleanup(func() {
		tx.Rollback()
		if sqlDB, err := database.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return tx
}

// newLimiters sets the login limits; register and re-authentication get limits no test reaches unless it sets them.
func newLimiters(loginPerEmail int, loginPerIP int) Limiters {
	return Limiters{
		LoginPerEmail: ratelimit.New(loginPerEmail, time.Minute),
		LoginPerIP:    ratelimit.New(loginPerIP, time.Minute),
		RegisterPerIP: ratelimit.New(1000, time.Minute),
		ReauthPerUser: ratelimit.New(1000, time.Minute),

		ResendVerificationPerUser: ratelimit.New(1000, time.Minute),
		ForgotPasswordPerIP:       ratelimit.New(1000, time.Minute),
		ForgotPasswordPerEmail:    ratelimit.New(1000, time.Minute),
	}
}

// fakeSender keeps the emails instead of sending them; the buffer is larger than any test sends.
type fakeSender struct {
	messages chan mail.Message
}

func (sender fakeSender) Send(_ context.Context, message mail.Message) error {
	sender.messages <- message
	return nil
}

func newTestService(t *testing.T, limiters Limiters) *Service {
	emails := EmailSettings{Sender: fakeSender{messages: make(chan mail.Message, 100)}, AppURL: testAllowedOrigin}

	return NewService(openTestDB(t), limiters, NewPasswordHasher(4), emails, OAuthSettings{})
}

// verifyTestUser marks the email verified, for tests about something else: unverified, only /me answers.
func verifyTestUser(t *testing.T, service *Service, userID uuid.UUID) {
	t.Helper()

	err := service.db.Model(&db.User{}).Where("id = ?", userID).Update("email_verified_at", time.Now()).Error
	if err != nil {
		t.Fatalf("verify email: %v", err)
	}
}

// newEmail is unique so tests never collide with rows already in the database.
func newEmail() string {
	return "user-" + uuid.NewString() + "@example.test"
}

func registerTestUser(t *testing.T, service *Service, email string) userResponse {
	t.Helper()

	request := registerRequest{Email: email, Password: testPassword}

	session, err := service.Register(context.Background(), request, testClient)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	return session.user
}

func login(service *Service, email string, password string) (signedIn, error) {
	return service.Login(context.Background(), loginRequest{Email: email, Password: password}, testClient)
}

func TestRegister(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	email := newEmail()

	user := registerTestUser(t, service, "  "+strings.ToUpper(email)+" ")
	if user.Email != email {
		t.Fatalf("email = %q, want it trimmed and lowercased", user.Email)
	}

	var ownedWorkspaces int64
	service.db.Table("workspace_members").Where("user_id = ? AND role = ?", user.ID, RoleOwner).Count(&ownedWorkspaces)
	if ownedWorkspaces != 1 {
		t.Fatalf("owned workspaces = %d, want the personal one", ownedWorkspaces)
	}

	_, err := service.Register(ctx, registerRequest{Email: email, Password: testPassword}, testClient)
	if !errors.Is(err, errEmailTaken) {
		t.Fatalf("second register = %v, want email_taken", err)
	}

	_, err = service.Register(ctx, registerRequest{Email: newEmail(), Password: "short"}, testClient)
	if !errors.Is(err, errWeakPassword) {
		t.Fatalf("short password = %v, want invalid_params", err)
	}
}

func TestLoginWithWrongCredentials(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	email := newEmail()
	registerTestUser(t, service, email)

	_, err := login(service, email, "wrong horse battery staple")
	if !errors.Is(err, errInvalidCredentials) {
		t.Fatalf("wrong password = %v, want invalid_credentials", err)
	}

	_, err = login(service, newEmail(), testPassword)
	if !errors.Is(err, errInvalidCredentials) {
		t.Fatalf("unknown email = %v, want the same invalid_credentials", err)
	}

	first, err := login(service, strings.ToUpper(email), testPassword)
	if err != nil {
		t.Fatalf("right credentials: %v", err)
	}

	second, err := login(service, email, testPassword)
	if err != nil {
		t.Fatalf("right credentials again: %v", err)
	}

	if first.sessionToken == "" || first.sessionToken == second.sessionToken {
		t.Fatal("every login must create a new session")
	}
}

func TestLoginRateLimit(t *testing.T) {
	t.Run("per email", func(t *testing.T) {
		service := newTestService(t, newLimiters(2, 100))
		email := newEmail()
		registerTestUser(t, service, email)

		for range 2 {
			_, err := login(service, email, "wrong horse battery staple")
			if !errors.Is(err, errInvalidCredentials) {
				t.Fatalf("failed login = %v, want invalid_credentials", err)
			}
		}

		_, err := login(service, email, testPassword)
		if !errors.Is(err, httpx.ErrRateLimited) {
			t.Fatalf("login past the limit = %v, want rate_limited even with the right password", err)
		}
	})

	t.Run("per IP", func(t *testing.T) {
		service := newTestService(t, newLimiters(100, 2))
		victim := newEmail()
		registerTestUser(t, service, victim)

		for range 2 {
			_, _ = login(service, newEmail(), testPassword)
		}

		_, err := login(service, victim, testPassword)
		if !errors.Is(err, httpx.ErrRateLimited) {
			t.Fatalf("login from a blocked IP = %v, want rate_limited", err)
		}
	})

	t.Run("successes do not count for the IP", func(t *testing.T) {
		service := newTestService(t, newLimiters(100, 2))
		email := newEmail()
		registerTestUser(t, service, email)

		for range 3 {
			_, err := login(service, email, testPassword)
			if err != nil {
				t.Fatalf("successful logins past the IP limit: %v, want them not counted", err)
			}
		}

		for range 2 {
			_, _ = login(service, email, "wrong horse battery staple")
		}

		_, err := login(service, email, testPassword)
		if !errors.Is(err, httpx.ErrRateLimited) {
			t.Fatalf("login after the IP's failures = %v, want rate_limited", err)
		}
	})

	t.Run("a blocked IP does not count the email", func(t *testing.T) {
		service := newTestService(t, newLimiters(1, 1))
		victim := newEmail()
		registerTestUser(t, service, victim)

		_, _ = login(service, newEmail(), testPassword)

		for range 3 {
			_, err := login(service, victim, testPassword)
			if !errors.Is(err, httpx.ErrRateLimited) {
				t.Fatalf("login from a blocked IP = %v, want rate_limited", err)
			}
		}

		otherClient := testClient
		otherClient.IP = "198.51.100.9"

		request := loginRequest{Email: victim, Password: testPassword}
		_, err := service.Login(context.Background(), request, otherClient)
		if err != nil {
			t.Fatalf("login from another IP: %v; attempts refused by the IP limit must not count for the email", err)
		}
	})

	t.Run("success resets the email count", func(t *testing.T) {
		service := newTestService(t, newLimiters(2, 100))
		email := newEmail()
		registerTestUser(t, service, email)

		_, _ = login(service, email, "wrong horse battery staple")

		_, err := login(service, email, testPassword)
		if err != nil {
			t.Fatalf("login under the limit: %v", err)
		}

		_, _ = login(service, email, "wrong horse battery staple")

		_, err = login(service, email, testPassword)
		if err != nil {
			t.Fatalf("a success must reset the count: %v", err)
		}
	})
}

func TestRevokedToken(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	user := registerTestUser(t, service, newEmail())

	request := createTokenRequest{Name: "cli", Scope: ScopeDocsRead, Password: "wrong"}

	_, err := service.CreateToken(ctx, sessionCaller{userID: user.ID}, request)
	if !errors.Is(err, errInvalidPassword) {
		t.Fatalf("create with a wrong password = %v, want invalid_password", err)
	}

	request.Password = testPassword

	created, err := service.CreateToken(ctx, sessionCaller{userID: user.ID}, request)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	principal, err := service.ResolveToken(ctx, created.Token)
	isReadToken := principal.UserID == user.ID && principal.Scope == ScopeDocsRead
	if err != nil || !isReadToken {
		t.Fatalf("live token: principal=%+v err=%v", principal, err)
	}

	other := registerTestUser(t, service, newEmail())
	err = service.RevokeToken(ctx, other.ID, created.ID)
	if !errors.Is(err, errTokenNotFound) {
		t.Fatalf("revoke another user's token = %v, want token_not_found", err)
	}

	err = service.RevokeToken(ctx, user.ID, created.ID)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}

	_, err = service.ResolveToken(ctx, created.Token)
	if !errors.Is(err, errUnauthenticated) {
		t.Fatalf("revoked token = %v, want unauthenticated", err)
	}

	tokens, err := service.ListTokens(ctx, user.ID)
	if err != nil || len(tokens) != 0 {
		t.Fatalf("list after revoke: tokens=%v err=%v, want none", tokens, err)
	}

	err = service.RevokeToken(ctx, user.ID, created.ID)
	if !errors.Is(err, errTokenNotFound) {
		t.Fatalf("revoke twice = %v, want token_not_found", err)
	}
}

// Through the router: what a client with a token actually gets.
func TestTokenThroughMiddleware(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	router := newTestRouter(NewHandler(service, testAllowedOrigin))
	ctx := context.Background()
	user := registerTestUser(t, service, newEmail())
	verifyTestUser(t, service, user.ID)

	createToken := func(scope string) createdTokenResponse {
		request := createTokenRequest{Name: scope, Scope: scope, Password: testPassword}

		created, err := service.CreateToken(ctx, sessionCaller{userID: user.ID}, request)
		if err != nil {
			t.Fatalf("create %s token: %v", scope, err)
		}

		return created
	}

	readToken := createToken(ScopeDocsRead)
	writeToken := createToken(ScopeDocsWrite)
	bearer := func(created createdTokenResponse) []string {
		return []string{"Authorization", "Bearer " + created.Token}
	}

	// /probe is not in tokenRoutes: tokens are refused by default, whatever their scope. Which routes accept a token,
	// and the docs:read scope on them, are checked through the real routes in cmd/api.
	for _, token := range []createdTokenResponse{readToken, writeToken} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			recorder := sendRequest(router, method, "/probe", bearer(token)...)
			if recorder.Code != http.StatusForbidden || getErrorCode(t, recorder) != "forbidden" {
				t.Fatalf("%s token, %s /probe = %d, want 403 forbidden", token.Scope, method, recorder.Code)
			}
		}
	}

	recorder := sendRequest(router, http.MethodGet, "/me", bearer(writeToken)...)
	if recorder.Code != http.StatusForbidden || getErrorCode(t, recorder) != "forbidden" {
		t.Fatalf("token on /me = %d %q, want 403 forbidden", recorder.Code, recorder.Body.String())
	}

	recorder = sendRequest(router, http.MethodGet, "/probe", "Authorization", "bearer "+writeToken.Token)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("lowercase bearer = %d, want the token read (then refused on /probe with 403)", recorder.Code)
	}

	err := service.RevokeToken(ctx, user.ID, writeToken.ID)
	if err != nil {
		t.Fatalf("revoke: %v", err)
	}

	recorder = sendRequest(router, http.MethodGet, "/probe", bearer(writeToken)...)
	if recorder.Code != http.StatusUnauthorized || getErrorCode(t, recorder) != "unauthenticated" {
		t.Fatalf("revoked token = %d %q, want 401 unauthenticated", recorder.Code, recorder.Body.String())
	}

	session, err := login(service, user.Email, testPassword)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	cookie := sessionCookieName + "=" + session.sessionToken

	recorder = sendRequest(router, http.MethodGet, "/me", "Cookie", cookie)
	if recorder.Code != http.StatusOK {
		t.Fatalf("session on /me = %d, want 200", recorder.Code)
	}

	recorder = sendRequest(router, http.MethodGet, "/probe", "Cookie", cookie)
	if recorder.Code != http.StatusOK {
		t.Fatalf("session on /probe = %d, want 200: only tokens are refused by default", recorder.Code)
	}
}

func TestRegisterRateLimit(t *testing.T) {
	limiters := newLimiters(100, 100)
	limiters.RegisterPerIP = ratelimit.New(2, time.Minute)
	service := newTestService(t, limiters)

	registerTestUser(t, service, newEmail())
	registerTestUser(t, service, newEmail())

	request := registerRequest{Email: newEmail(), Password: testPassword}
	_, err := service.Register(context.Background(), request, testClient)
	if !errors.Is(err, httpx.ErrRateLimited) {
		t.Fatalf("third registration from one IP = %v, want rate_limited", err)
	}
}

// Wrong passwords when creating a token are limited per user; a success resets the count.
func TestCreateTokenPasswordLimit(t *testing.T) {
	limiters := newLimiters(100, 100)
	limiters.ReauthPerUser = ratelimit.New(2, time.Minute)
	service := newTestService(t, limiters)
	ctx := context.Background()
	user := registerTestUser(t, service, newEmail())

	wrong := createTokenRequest{Name: "cli", Scope: ScopeDocsRead, Password: "wrong horse battery staple"}
	right := createTokenRequest{Name: "cli", Scope: ScopeDocsRead, Password: testPassword}

	_, err := service.CreateToken(ctx, sessionCaller{userID: user.ID}, wrong)
	if !errors.Is(err, errInvalidPassword) {
		t.Fatalf("first wrong password = %v, want invalid_password", err)
	}

	_, err = service.CreateToken(ctx, sessionCaller{userID: user.ID}, right)
	if err != nil {
		t.Fatalf("right password under the limit: %v", err)
	}

	for range 2 {
		_, _ = service.CreateToken(ctx, sessionCaller{userID: user.ID}, wrong)
	}

	_, err = service.CreateToken(ctx, sessionCaller{userID: user.ID}, right)
	if !errors.Is(err, httpx.ErrRateLimited) {
		t.Fatalf("past the limit = %v, want rate_limited even with the right password", err)
	}
}

// Signing in again ends the session the browser already had.
func TestLoginEndsPreviousSession(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	email := newEmail()
	registerTestUser(t, service, email)

	first, err := login(service, email, testPassword)
	if err != nil {
		t.Fatalf("first login: %v", err)
	}

	client := testClient
	client.previousSessionToken = first.sessionToken

	second, err := service.Login(ctx, loginRequest{Email: email, Password: testPassword}, client)
	if err != nil {
		t.Fatalf("second login: %v", err)
	}

	_, err = service.ResolveSession(ctx, first.sessionToken)
	if !errors.Is(err, errUnauthenticated) {
		t.Fatalf("previous session = %v, want ended", err)
	}

	_, err = service.ResolveSession(ctx, second.sessionToken)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
}

func TestUserAgentIsTruncated(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	client := testClient
	client.UserAgent = strings.Repeat("A", 1000)

	request := registerRequest{Email: newEmail(), Password: testPassword}
	session, err := service.Register(context.Background(), request, client)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	var stored db.Session
	service.db.Where("token_hash = ?", hashSecret(session.sessionToken)).First(&stored)
	if len(stored.UserAgent) != maxUserAgentLength {
		t.Fatalf("stored user agent has %d characters, want %d", len(stored.UserAgent), maxUserAgentLength)
	}
}

// The cleanup job deletes ended sessions of everyone, not only of a user who signs in again.
func TestDeleteEndedSessions(t *testing.T) {
	service := newTestService(t, newLimiters(100, 100))
	ctx := context.Background()
	email := newEmail()
	registerTestUser(t, service, email)

	session, err := login(service, email, testPassword)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	tokenHash := hashSecret(session.sessionToken)
	expired := time.Now().Add(-time.Minute)
	service.db.Model(&db.Session{}).Where("token_hash = ?", tokenHash).Update("expires_at", expired)

	removed, err := service.DeleteEndedSessions(ctx)
	if err != nil || removed < 1 {
		t.Fatalf("removed = %d, err = %v; want the expired session deleted", removed, err)
	}

	var left int64
	service.db.Model(&db.Session{}).Where("token_hash = ?", tokenHash).Count(&left)
	if left != 0 {
		t.Fatal("the expired session must be gone")
	}
}
