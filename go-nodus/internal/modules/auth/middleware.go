package auth

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
)

// Routes answered without signing in. An unknown route (empty path) passes so it gets its 404.
var publicRoutes = map[string]bool{
	"":                         true,
	"/health":                  true,
	"/swagger/*any":            true,
	"/auth/register":           true,
	"/auth/login":              true,
	"/auth/verify-email":       true,
	"/auth/password/forgot":    true,
	"/auth/password/reset":     true,
	"/auth/:provider/start":    true,
	"/auth/:provider/callback": true,
}

// Routes a signed-in user whose email is not verified may still call; every other one answers 403 email_not_verified.
// Keys are "METHOD route pattern", like tokenRoutes.
var unverifiedRoutes = map[string]bool{
	"GET /me":                        true,
	"POST /auth/logout":              true,
	"POST /auth/logout-all":          true,
	"POST /auth/verify-email/resend": true,
}

// UnverifiedRoutes lists the routes open to an unverified email, sorted, for tests.
func UnverifiedRoutes() []string {
	return slices.Sorted(maps.Keys(unverifiedRoutes))
}

// Authenticate runs on every route. It checks the Origin of writes, then reads `Authorization: Bearer <token>`
// or the nodus_session cookie, answers 401 when neither is valid, and stores the Principal for the handlers.
func (handler *Handler) Authenticate() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		// Before the public routes return: login and register are writes too (login CSRF).
		err := handler.checkOrigin(ginContext)
		if err != nil {
			httpx.AbortWithError(ginContext, err)
			return
		}

		if publicRoutes[ginContext.FullPath()] {
			return
		}

		principal, err := handler.resolvePrincipal(ginContext)
		if err != nil {
			httpx.AbortWithError(ginContext, err)
			return
		}

		// Tokens are refused by default: only the routes in tokenRoutes accept them.
		isToken := principal.AuthMethod == AuthMethodToken
		if isToken && !AllowsToken(ginContext.Request.Method, ginContext.FullPath()) {
			httpx.AbortWithError(ginContext, httpx.ErrForbidden)
			return
		}

		// Sessions and tokens alike, after 401 and before membership (404).
		if !principal.EmailVerified && !unverifiedRoutes[ginContext.Request.Method+" "+ginContext.FullPath()] {
			httpx.AbortWithError(ginContext, errEmailNotVerified)
			return
		}

		// The token scope is checked by workspace.CanAccess, after membership, to keep 401 → 404 → 403.
		ginContext.Set(principalKey, principal)
	}
}

func (handler *Handler) resolvePrincipal(ginContext *gin.Context) (Principal, error) {
	ctx := ginContext.Request.Context()

	header := ginContext.GetHeader("Authorization")
	if header != "" {
		token, ok := parseBearer(header)
		if !ok {
			return Principal{}, errUnauthenticated
		}

		return handler.service.ResolveToken(ctx, token)
	}

	sessionToken, err := ginContext.Cookie(sessionCookieName)
	if err != nil || sessionToken == "" {
		return Principal{}, errUnauthenticated
	}

	return handler.service.ResolveSession(ctx, sessionToken)
}

// checkOrigin: a write sent by a browser must come from the frontend or the API itself (CSRF, ADR-002).
// It holds for every route, public ones included. Tools (curl, MCP) send no Origin and pass.
func (handler *Handler) checkOrigin(ginContext *gin.Context) error {
	origin := ginContext.GetHeader("Origin")
	if isReadMethod(ginContext.Request.Method) || origin == "" || handler.isTrustedOrigin(ginContext, origin) {
		return nil
	}

	return httpx.ErrForbidden
}

// The frontend, or the API's own pages (Swagger UI): a site on another origin cannot send either value.
func (handler *Handler) isTrustedOrigin(ginContext *gin.Context, origin string) bool {
	if origin == handler.allowedOrigin {
		return true
	}

	parsed, err := url.Parse(origin)

	return err == nil && parsed.Host == ginContext.Request.Host
}

// parseBearer reads `Authorization: Bearer <token>`. The scheme name is case-insensitive (RFC 7235), so "bearer"
// and "BEARER" work too.
func parseBearer(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)

	return token, token != ""
}

func isReadMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}
