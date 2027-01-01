package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"go-nodus/internal/config"
	"go-nodus/internal/httpx"
	"go-nodus/internal/mail"
	"go-nodus/internal/modules/auth"
)

// Routes answered before any credential is read.
var publicRoutes = map[string]bool{
	"GET /health":                true,
	"POST /auth/register":        true,
	"POST /auth/login":           true,
	"POST /auth/verify-email":    true,
	"POST /auth/password/forgot": true,
	"POST /auth/password/reset":  true,

	"GET /auth/:provider/start":    true,
	"GET /auth/:provider/callback": true,
}

// Every entry of auth's tokenRoutes must be a route that exists: a typo there would silently close a docs route to
// tokens. No database is needed, so this runs in CI.
func TestTokenRoutesExist(t *testing.T) {
	built := buildModules(nil, testOrigin, mail.LogSender{}, config.OAuth{})
	router := httpx.NewRouter(testOrigin, built.authenticate, built.modules...)

	registered := map[string]bool{}
	for _, route := range router.Routes() {
		registered[route.Method+" "+route.Path] = true
	}

	for _, route := range auth.TokenRoutes() {
		if !registered[route] {
			t.Errorf("tokenRoutes lists %q, which is not a registered route", route)
		}
	}

	// A typo here would lock unverified users out of /me and the resend route.
	for _, route := range auth.UnverifiedRoutes() {
		if !registered[route] {
			t.Errorf("unverifiedRoutes lists %q, which is not a registered route", route)
		}
	}
}

// fillParams turns a route pattern into a path, with a fresh UUID for every :param.
func fillParams(pattern string) string {
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[i] = uuid.NewString()
		}
	}

	return strings.Join(parts, "/")
}

// Tokens are refused by default: a token on any route that tokenRoutes does not list gets 403, before the route's
// own checks run. A route added later without a thought for tokens is therefore closed to them.
func TestTokenRefusedOutsideTokenRoutes(t *testing.T) {
	api := newTestAPI(t)
	alice := api.register()
	writeToken := api.createToken(alice, "docs:write")

	for _, route := range api.router.Routes() {
		key := route.Method + " " + route.Path
		if publicRoutes[key] || auth.AllowsToken(route.Method, route.Path) {
			continue
		}

		t.Run(key, func(t *testing.T) {
			api.t = t
			api.expect(api.send(route.Method, fillParams(route.Path), writeToken, nil), http.StatusForbidden, "forbidden")
		})
	}
}
