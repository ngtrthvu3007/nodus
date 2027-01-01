package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"go-nodus/internal/db"
	"go-nodus/internal/httpx"
)

const signInPagePath = "/login"

var (
	errProviderNotFound = httpx.NewError(http.StatusNotFound, "provider_not_found", "Sign-in provider is not available")
	errInvalidRedirect  = httpx.NewError(http.StatusBadRequest, "invalid_redirect", "Redirect is not allowed")
	errProviderDenied   = httpx.NewError(http.StatusBadRequest, "provider_denied", "Sign-in was cancelled")
	errProviderFailed   = httpx.NewError(http.StatusBadGateway, "provider_failed", "Sign-in with the provider failed")
	errEmailMissing     = httpx.NewError(
		http.StatusForbidden,
		"provider_email_missing",
		"The provider did not share your email: make it public there, then try again",
	)
	errEmailUnverified = httpx.NewError(
		http.StatusForbidden,
		"provider_email_not_verified",
		"Verify your email at the provider first",
	)
	errAccountExists = httpx.NewError(
		http.StatusConflict,
		"account_exists",
		"This email already has an account: sign in to it, then link the provider",
	)
)

// startedFlow is where to send the browser, and the cookie it must bring back.
type startedFlow struct {
	authorizationURL string
	flowCookie       string
}

// finishedFlow has a sessionToken after a sign-in and a reauthCookie after a reauth.
type finishedFlow struct {
	redirectURL  string
	sessionToken string
	reauthCookie string
}

// callbackParams is what the browser brings back from the provider.
type callbackParams struct {
	Code       string
	State      string
	Error      string
	flowCookie string
}

func (service *Service) StartOAuth(providerName string, redirect string) (startedFlow, error) {
	return service.startFlow(oauthFlow{Provider: providerName, Kind: flowSignIn}, redirect)
}

// StartLink re-authenticates the user, then starts a flow that adds the provider to their account.
func (service *Service) StartLink(
	ctx context.Context,
	caller sessionCaller,
	providerName string,
	request linkProviderRequest,
) (startedFlow, error) {
	flow := oauthFlow{Provider: providerName, Kind: flowLink, UserID: caller.userID}

	started, err := service.startFlow(flow, request.Redirect)
	if err != nil {
		return startedFlow{}, err
	}

	err = service.reauthenticate(ctx, caller, request.Password)
	if err != nil {
		return startedFlow{}, err
	}

	return started, nil
}

// StartReauth starts a flow that proves the user can still sign in with a provider they linked.
func (service *Service) StartReauth(
	caller sessionCaller,
	providerName string,
	request reauthRequest,
) (startedFlow, error) {
	flow := oauthFlow{Provider: providerName, Kind: flowReauth, UserID: caller.userID}

	return service.startFlow(flow, request.Redirect)
}

// startFlow completes the flow with fresh secrets and builds the URL to open.
func (service *Service) startFlow(flow oauthFlow, redirect string) (startedFlow, error) {
	provider, ok := service.oauth.providers[flow.Provider]
	if !ok {
		return startedFlow{}, errProviderNotFound
	}

	redirectURL, err := service.parseRedirect(redirect)
	if err != nil {
		return startedFlow{}, err
	}

	flow.State = generateSecret()
	flow.Nonce = generateSecret()
	flow.Verifier = generateSecret()
	flow.RedirectURL = redirectURL
	flow.ExpiresAt = time.Now().Add(oauthFlowLifetime).Unix()

	flowCookie, err := buildSignedCookie(flow, flowCookiePurpose, service.cookieKey)
	if err != nil {
		return startedFlow{}, err
	}

	return startedFlow{
		authorizationURL: provider.buildAuthorizationURL(flow, service.oauth.getCallbackURL(flow.Provider)),
		flowCookie:       flowCookie,
	}, nil
}

// parseRedirect accepts only pages of the frontend, so the API cannot send a user to another site after sign-in.
func (service *Service) parseRedirect(redirect string) (string, error) {
	if redirect == "" {
		return service.emails.AppURL + "/", nil
	}

	parsed, err := url.Parse(redirect)
	if err != nil || parsed.User != nil || parsed.Scheme+"://"+parsed.Host != service.emails.AppURL {
		return "", errInvalidRedirect
	}

	return parsed.String(), nil
}

// FinishOAuth handles the return from the provider. On an error it still says where to send the browser: the sign-in
// page, or the page that started a link or reauth.
func (service *Service) FinishOAuth(
	ctx context.Context,
	providerName string,
	params callbackParams,
	client clientInfo,
) (finishedFlow, error) {
	signInPage := finishedFlow{redirectURL: service.emails.AppURL + signInPagePath}

	provider, ok := service.oauth.providers[providerName]
	if !ok {
		return signInPage, errProviderNotFound
	}

	flow, err := parseFlowCookie(params.flowCookie, service.cookieKey, providerName, params.State, time.Now())
	if err != nil {
		return signInPage, err
	}

	if flow.Kind == flowSignIn {
		identity, err := service.getIdentity(ctx, provider, flow, params)
		if err != nil {
			return signInPage, err
		}

		sessionToken, err := service.signInWithIdentity(ctx, identity, client)
		if err != nil {
			return signInPage, err
		}

		return finishedFlow{redirectURL: flow.RedirectURL, sessionToken: sessionToken}, nil
	}

	finished := finishedFlow{redirectURL: flow.RedirectURL}

	// The browser must still be signed in to the account that started the flow.
	principal, err := service.ResolveSession(ctx, client.previousSessionToken)
	if err != nil {
		return signInPage, err
	}

	if principal.UserID != flow.UserID {
		return finished, errInvalidState
	}

	identity, err := service.getIdentity(ctx, provider, flow, params)
	if err != nil {
		return finished, err
	}

	if flow.Kind == flowReauth {
		finished.reauthCookie, err = service.issueReauthProof(ctx, principal, identity)
		return finished, err
	}

	return finished, service.linkIdentity(ctx, principal, identity)
}

func (service *Service) getIdentity(
	ctx context.Context,
	provider oauthProvider,
	flow oauthFlow,
	params callbackParams,
) (oauthIdentity, error) {
	if params.Error == "access_denied" {
		return oauthIdentity{}, errProviderDenied
	}

	if params.Error != "" || params.Code == "" {
		slog.ErrorContext(ctx, "oauth provider returned an error", "provider", flow.Provider, "error", params.Error)
		return oauthIdentity{}, errProviderFailed
	}

	identity, err := provider.getIdentity(ctx, flow, params.Code, service.oauth.getCallbackURL(flow.Provider))
	if err != nil {
		slog.ErrorContext(ctx, "oauth provider failed", "provider", flow.Provider, "err", err)
		return oauthIdentity{}, errProviderFailed
	}

	return identity, nil
}

func (service *Service) signInWithIdentity(
	ctx context.Context,
	identity oauthIdentity,
	client clientInfo,
) (string, error) {
	var sessionToken string
	err := service.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userID, err := getOrCreateIdentityUser(tx, identity)
		if err != nil {
			return err
		}

		err = deleteEndedSessions(tx, userID)
		if err != nil {
			return err
		}

		sessionToken, err = replaceSession(tx, userID, client)
		return err
	})

	return sessionToken, err
}

// getOrCreateIdentityUser never joins an existing account by email: its owner links the provider while signed in.
func getOrCreateIdentityUser(tx *gorm.DB, identity oauthIdentity) (uuid.UUID, error) {
	// The lock makes a password reset, which removes identities then sessions, wait and end this session too.
	linked, err := findIdentity(tx.Clauses(lockRow), identity)
	if err == nil {
		return linked.UserID, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return uuid.Nil, err
	}

	if identity.email == "" {
		return uuid.Nil, errEmailMissing
	}

	if !identity.emailVerified {
		return uuid.Nil, errEmailUnverified
	}

	now := time.Now()
	user := db.User{Email: identity.email, EmailVerifiedAt: &now}

	err = tx.Create(&user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return uuid.Nil, errAccountExists
	}

	if err != nil {
		return uuid.Nil, err
	}

	err = createPersonalWorkspace(tx, user.ID)
	if err != nil {
		return uuid.Nil, err
	}

	return user.ID, createIdentity(tx, user.ID, identity)
}

// issueReauthProof: only a provider account already linked to this user proves it is them.
func (service *Service) issueReauthProof(
	ctx context.Context,
	principal Principal,
	identity oauthIdentity,
) (string, error) {
	linked, err := findIdentity(service.db.WithContext(ctx), identity)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	if err != nil || linked.UserID != principal.UserID {
		return "", errProviderNotLinked
	}

	proof := reauthProof{
		UserID:    principal.UserID,
		SessionID: principal.SessionID,
		ExpiresAt: time.Now().Add(reauthLifetime).Unix(),
	}

	return buildSignedCookie(proof, reauthCookiePurpose, service.cookieKey)
}

// buildErrorRedirect sends the browser to a page of the app with ?error=<code>: a callback is opened by the browser,
// which would show a JSON error as it is.
func buildErrorRedirect(ctx context.Context, redirectURL string, err error) string {
	code := "internal"

	var apiErr *httpx.Error
	if errors.As(err, &apiErr) {
		code = apiErr.Code
	} else {
		slog.ErrorContext(ctx, "oauth callback failed", "err", err)
	}

	page, parseErr := url.Parse(redirectURL)
	if parseErr != nil {
		return redirectURL
	}

	query := page.Query()
	query.Set("error", code)
	page.RawQuery = query.Encode()

	return page.String()
}
