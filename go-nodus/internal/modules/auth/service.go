package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
	"go-nodus/internal/ratelimit"
)

const (
	sessionIdleTimeout = 14 * 24 * time.Hour
	sessionLifetime    = 30 * 24 * time.Hour
	// last_used_at of sessions and tokens is written at most once per interval, not on every request.
	lastUsedWriteInterval = time.Minute
	// sessions.user_agent is cut to this many characters: the header has no length limit of its own.
	maxUserAgentLength = 255

	personalWorkspaceName = "Personal"
)

var (
	errUnauthenticated    = httpx.NewError(http.StatusUnauthorized, "unauthenticated", "Sign in to continue")
	errInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "invalid_credentials", "Wrong email or password")
	errInvalidPassword    = httpx.NewError(http.StatusForbidden, "invalid_password", "Password is incorrect")
	errEmailTaken         = httpx.NewError(http.StatusConflict, "email_taken", "Email is already registered")
)

// Limiters cap the routes that check a password or create an account. Every attempt counts, and a success resets
// the count of its own key (email or user), not the per-IP ones.
type Limiters struct {
	LoginPerEmail *ratelimit.Limiter
	LoginPerIP    *ratelimit.Limiter
	RegisterPerIP *ratelimit.Limiter
	// Wrong passwords when creating a token or changing sign-in methods, per signed-in user.
	ReauthPerUser *ratelimit.Limiter
	// Emails asked for: a new verification link per user, a reset link per IP and per email.
	ResendVerificationPerUser *ratelimit.Limiter
	ForgotPasswordPerIP       *ratelimit.Limiter
	ForgotPasswordPerEmail    *ratelimit.Limiter
}

// EmailSettings is how one-time links are sent, and the frontend origin they point to.
type EmailSettings struct {
	Sender mail.Sender
	AppURL string
}

type Service struct {
	db       *gorm.DB
	limiters Limiters
	hasher   *PasswordHasher
	emails   EmailSettings
	oauth    OAuthSettings
	// Signs the cookies of OAuth flows and reauths. Made at start, kept in memory: a restart ends those in progress.
	// Several API instances would need a shared key.
	cookieKey []byte
	// Work left running after a request answered (emails, reset links), so tests can wait for it.
	background sync.WaitGroup
}

func NewService(
	database *gorm.DB,
	limiters Limiters,
	hasher *PasswordHasher,
	emails EmailSettings,
	oauth OAuthSettings,
) *Service {
	return &Service{
		db:        database,
		limiters:  limiters,
		hasher:    hasher,
		emails:    emails,
		oauth:     oauth,
		cookieKey: []byte(generateSecret()),
	}
}

// WaitBackground waits for the emails still being sent; each one ends within emailSendTimeout. Shutdown calls it
// before closing the database, so a link the API already answered for is still sent.
func (service *Service) WaitBackground() {
	service.background.Wait()
}

// Register creates the account, its personal workspace (the user is owner), a session and a verification link, in
// one transaction. The link is emailed after the commit.
func (service *Service) Register(ctx context.Context, request registerRequest, client clientInfo) (signedIn, error) {
	if !service.limiters.RegisterPerIP.Attempt(client.IP) {
		return signedIn{}, httpx.ErrRateLimited
	}

	password := normalizePassword(request.Password)
	err := checkPassword(password)
	if err != nil {
		return signedIn{}, err
	}

	passwordHash, err := service.hasher.hash(ctx, password)
	if err != nil {
		return signedIn{}, err
	}

	user := db.User{Email: NormalizeEmail(request.Email), PasswordHash: &passwordHash}

	var sessionToken, verifyToken string
	err = service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Create(&user).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errEmailTaken
		}

		if err != nil {
			return err
		}

		err = createPersonalWorkspace(tx, user.ID)
		if err != nil {
			return err
		}

		verifyToken, err = issueEmailToken(tx, user.ID, emailTokenVerify)
		if err != nil {
			return err
		}

		sessionToken, err = replaceSession(tx, user.ID, client)
		return err
	})

	if err != nil {
		return signedIn{}, err
	}

	service.sendInBackground(ctx, service.buildVerifyMessage(user.Email, verifyToken))

	return signedIn{user: toUserResponse(user), sessionToken: sessionToken}, nil
}

// Login answers the same error, in about the same time, for an unknown email and a wrong password.
// Attempts are counted per IP, then per email, before the password is checked; past either limit every attempt is
// refused. A success resets the email's count and gives back its IP attempt, so many users behind one NAT are not
// blocked by their own successful logins.
func (service *Service) Login(ctx context.Context, request loginRequest, client clientInfo) (signedIn, error) {
	database := service.db.WithContext(ctx)
	email := NormalizeEmail(request.Email)

	// A blocked IP adds no email key, so it cannot grow the per-email map with random emails.
	if !service.limiters.LoginPerIP.Attempt(client.IP) {
		return signedIn{}, httpx.ErrRateLimited
	}

	if !service.limiters.LoginPerEmail.Attempt(email) {
		return signedIn{}, httpx.ErrRateLimited
	}

	user, err := service.checkCredentials(ctx, email, normalizePassword(request.Password))
	if err != nil {
		return signedIn{}, err
	}

	service.limiters.LoginPerEmail.Reset(email)
	service.limiters.LoginPerIP.Refund(client.IP)

	var sessionToken string
	err = database.Transaction(func(tx *gorm.DB) error {
		err := deleteEndedSessions(tx, user.ID)
		if err != nil {
			return err
		}

		sessionToken, err = replaceSession(tx, user.ID, client)
		return err
	})

	if err != nil {
		return signedIn{}, err
	}

	return signedIn{user: toUserResponse(*user), sessionToken: sessionToken}, nil
}

func (service *Service) Logout(ctx context.Context, sessionID uuid.UUID) error {
	return service.db.WithContext(ctx).Delete(&db.Session{}, "id = ?", sessionID).Error
}

// LogoutAll ends every session of the user, the current one included. Tokens stay valid.
func (service *Service) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return service.db.WithContext(ctx).Delete(&db.Session{}, "user_id = ?", userID).Error
}

// DeleteEndedSessions removes every expired or idle session, of every user; a job runs it periodically, so sessions
// of users who never come back do not pile up. It returns how many were removed.
func (service *Service) DeleteEndedSessions(ctx context.Context) (int64, error) {
	now := time.Now()

	result := service.db.WithContext(ctx).
		Where("expires_at <= ? OR last_used_at <= ?", now, now.Add(-sessionIdleTimeout)).
		Delete(&db.Session{})

	return result.RowsAffected, result.Error
}

// GetUser is the signed-in user with the workspaces they belong to (the same list as GET /workspaces).
func (service *Service) GetUser(ctx context.Context, userID uuid.UUID) (currentUserResponse, error) {
	database := service.db.WithContext(ctx)

	user, err := httpx.FindByID[db.User](database, userID, errUnauthenticated)
	if err != nil {
		return currentUserResponse{}, err
	}

	workspaces, err := ListWorkspaces(database, userID)
	if err != nil {
		return currentUserResponse{}, err
	}

	return currentUserResponse{
		ID:            user.ID,
		Email:         user.Email,
		EmailVerified: user.EmailVerifiedAt != nil,
		Workspaces:    workspaces,
	}, nil
}

// ListWorkspaces is every workspace the user is a member of, with their role, oldest first.
// It lives here so GET /me and GET /workspaces share one query (the workspace module imports auth).
func ListWorkspaces(tx *gorm.DB, userID uuid.UUID) ([]WorkspaceSummary, error) {
	workspaces := []WorkspaceSummary{}

	err := tx.Table("workspace_members").
		Select("workspaces.id, workspaces.name, workspace_members.role, "+
			"workspaces.personal_for_user_id IS NOT NULL AS is_personal_workspace").
		Joins("JOIN workspaces ON workspaces.id = workspace_members.workspace_id").
		Where("workspace_members.user_id = ?", userID).
		Order("workspaces.created_at, workspaces.id").
		Scan(&workspaces).Error

	return workspaces, err
}

// sessionRow is a live session with whether its user verified their email, read in one query.
type sessionRow struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	LastUsedAt      time.Time
	EmailVerifiedAt *time.Time
}

// ResolveSession finds the live session of a cookie value.
func (service *Service) ResolveSession(ctx context.Context, sessionToken string) (Principal, error) {
	database := service.db.WithContext(ctx)
	now := time.Now()
	idleSince := now.Add(-sessionIdleTimeout)

	var session sessionRow
	err := database.Table("sessions").
		Select("sessions.id, sessions.user_id, sessions.last_used_at, users.email_verified_at").
		Joins("JOIN users ON users.id = sessions.user_id").
		Where(
			"sessions.token_hash = ? AND sessions.expires_at > ? AND sessions.last_used_at > ?",
			hashSecret(sessionToken),
			now,
			idleSince,
		).
		Take(&session).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Principal{}, errUnauthenticated
	}

	if err != nil {
		return Principal{}, err
	}

	if now.Sub(session.LastUsedAt) > lastUsedWriteInterval {
		touchLastUsed(ctx, database.Model(&db.Session{}).Where("id = ?", session.ID), now)
	}

	return Principal{
		UserID:        session.UserID,
		AuthMethod:    AuthMethodSession,
		SessionID:     session.ID,
		EmailVerified: session.EmailVerifiedAt != nil,
	}, nil
}

// touchLastUsed records when a session or token was last used. It is bookkeeping, not part of the request: a failure
// is logged and the request goes on.
func touchLastUsed(ctx context.Context, query *gorm.DB, now time.Time) {
	err := query.Update("last_used_at", now).Error
	if err != nil {
		slog.WarnContext(ctx, "could not record last use", "err", err)
	}
}

// checkCredentials returns errInvalidCredentials for an unknown email, an account without a password
// (OAuth only) and a wrong password alike, and runs argon2 in all three, so the time taken does not tell them apart.
func (service *Service) checkCredentials(ctx context.Context, email string, password string) (*db.User, error) {
	var user db.User
	err := service.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err != nil || user.PasswordHash == nil {
		err = service.hasher.verifyDummy(ctx, password)
		if err != nil {
			return nil, err
		}

		return nil, errInvalidCredentials
	}

	ok, err := service.hasher.verify(ctx, password, *user.PasswordHash)
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errInvalidCredentials
	}

	return &user, nil
}

func createPersonalWorkspace(tx *gorm.DB, userID uuid.UUID) error {
	workspace := db.Workspace{Name: personalWorkspaceName, PersonalForUserID: &userID}

	err := tx.Create(&workspace).Error
	if err != nil {
		return err
	}

	member := db.WorkspaceMember{WorkspaceID: workspace.ID, UserID: userID, Role: RoleOwner}

	return tx.Create(&member).Error
}

// replaceSession ends the session the browser already had (another account, or the same one) and always makes a new
// one, never reusing a token: this prevents session fixation.
func replaceSession(tx *gorm.DB, userID uuid.UUID, client clientInfo) (string, error) {
	if client.previousSessionToken != "" {
		err := tx.Delete(&db.Session{}, "token_hash = ?", hashSecret(client.previousSessionToken)).Error
		if err != nil {
			return "", err
		}
	}

	sessionToken := generateSecret()
	now := time.Now()

	session := db.Session{
		UserID:     userID,
		TokenHash:  hashSecret(sessionToken),
		UserAgent:  truncateRunes(client.UserAgent, maxUserAgentLength),
		IP:         client.IP,
		LastUsedAt: now,
		ExpiresAt:  now.Add(sessionLifetime),
	}

	err := tx.Create(&session).Error
	if err != nil {
		return "", err
	}

	return sessionToken, nil
}

// deleteEndedSessions removes the user's expired sessions at login; DeleteEndedSessions does the same for everyone.
func deleteEndedSessions(tx *gorm.DB, userID uuid.UUID) error {
	now := time.Now()

	return tx.Delete(
		&db.Session{},
		"user_id = ? AND (expires_at <= ? OR last_used_at <= ?)",
		userID,
		now,
		now.Add(-sessionIdleTimeout),
	).Error
}

// truncateRunes cuts by characters, not bytes, so a multi-byte character is never split.
func truncateRunes(text string, maxLength int) string {
	runes := []rune(text)
	if len(runes) <= maxLength {
		return text
	}

	return string(runes[:maxLength])
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func toUserResponse(user db.User) userResponse {
	return userResponse{ID: user.ID, Email: user.Email, EmailVerified: user.EmailVerifiedAt != nil}
}
