package main

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-nodus/internal/config"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
	"go-nodus/internal/modules/auth"
	"go-nodus/internal/modules/doc"
	"go-nodus/internal/modules/export"
	"go-nodus/internal/modules/folder"
	"go-nodus/internal/modules/link"
	"go-nodus/internal/modules/tree"
	"go-nodus/internal/modules/workspace"
	"go-nodus/internal/ratelimit"
)

// Rate limits (ADR-002). Fixed windows, counted in memory; every attempt counts, a success resets its own key.
const (
	loginAttemptsPerEmail = 5
	loginAttemptsPerIP    = 20
	loginWindow           = 15 * time.Minute

	registrationsPerIP = 10
	registrationWindow = time.Hour

	// Wrong passwords when creating a token or changing sign-in methods, per signed-in user.
	reauthAttemptsPerUser = 5
	reauthWindow          = 15 * time.Minute

	// Emails a user can ask for: a new verification link, a password reset link (per IP and per email).
	verificationResendsPerUser = 3
	passwordResetsPerIP        = 10
	passwordResetsPerEmail     = 3
	emailLinkWindow            = time.Hour

	// Members an owner may try to add, found or not, so the route cannot probe which emails have accounts.
	memberAddsPerUser = 20
	memberAddWindow   = 15 * time.Minute
)

// argon2id takes 19 MiB per run; more runs than this wait for a free slot.
const maxConcurrentPasswordHashes = 4

// apiModules is everything the router and the background jobs need.
type apiModules struct {
	authenticate gin.HandlerFunc
	modules      []httpx.Module
	// For the jobs that delete ended sessions and email links.
	authService *auth.Service
}

// buildModules constructs every API module with its dependencies. Emailed links point to allowedOrigin, the frontend.
func buildModules(
	database *gorm.DB,
	allowedOrigin string,
	mailSender mail.Sender,
	oauthConfig config.OAuth,
) apiModules {
	limiters := auth.Limiters{
		LoginPerEmail:             ratelimit.New(loginAttemptsPerEmail, loginWindow),
		LoginPerIP:                ratelimit.New(loginAttemptsPerIP, loginWindow),
		RegisterPerIP:             ratelimit.New(registrationsPerIP, registrationWindow),
		ReauthPerUser:             ratelimit.New(reauthAttemptsPerUser, reauthWindow),
		ResendVerificationPerUser: ratelimit.New(verificationResendsPerUser, emailLinkWindow),
		ForgotPasswordPerIP:       ratelimit.New(passwordResetsPerIP, emailLinkWindow),
		ForgotPasswordPerEmail:    ratelimit.New(passwordResetsPerEmail, emailLinkWindow),
	}
	emails := auth.EmailSettings{Sender: mailSender, AppURL: allowedOrigin}
	oauth := auth.NewOAuthSettings(oauthConfig.APIURL, map[string]auth.OAuthClient{
		auth.ProviderGitHub: auth.OAuthClient(oauthConfig.GitHub),
		auth.ProviderGoogle: auth.OAuthClient(oauthConfig.Google),
		auth.ProviderGitLab: auth.OAuthClient(oauthConfig.GitLab),
	})
	hasher := auth.NewPasswordHasher(maxConcurrentPasswordHashes)
	authService := auth.NewService(database, limiters, hasher, emails, oauth)
	authHandler := auth.NewHandler(authService, allowedOrigin)

	// One permission check (workspace.CanAccess) for every docs route; Guard runs it on routes with :workspaceId.
	guard := workspace.NewGuard(database)
	memberLimiter := ratelimit.New(memberAddsPerUser, memberAddWindow)

	treeService := tree.NewService(tree.NewRepository(database))

	return apiModules{
		authenticate: authHandler.Authenticate(),
		authService:  authService,
		modules: []httpx.Module{
			authHandler,
			workspace.NewHandler(workspace.NewService(database, memberLimiter)),
			tree.NewHandler(treeService, guard),
			folder.NewHandler(folder.NewService(database, treeService), guard),
			doc.NewHandler(doc.NewService(database, treeService), guard),
			link.NewHandler(link.NewService(database), guard),
			export.NewHandler(export.NewService(database, treeService), guard),
		},
	}
}
