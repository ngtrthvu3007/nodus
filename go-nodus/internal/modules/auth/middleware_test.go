package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"go-nodus/internal/httpx"
)

const (
	testAllowedOrigin = "http://app.test"
	testAPIHost       = "api.test"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// probeModule stands for any protected route: it answers 200 once the middleware lets the request through.
type probeModule struct{}

func (probeModule) RegisterRoutes(router gin.IRouter) {
	answerOK := func(ginContext *gin.Context) { ginContext.Status(http.StatusOK) }

	router.GET("/probe", answerOK)
	router.POST("/probe", answerOK)
}

func newTestRouter(handler *Handler) *gin.Engine {
	return httpx.NewRouter(testAllowedOrigin, handler.Authenticate(), handler, probeModule{})
}

// sendRequest calls the router; headers is a flat list of name, value pairs.
func sendRequest(router http.Handler, method string, path string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "http://"+testAPIHost+path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func getErrorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}

	err := json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("response is not the error envelope: %q", recorder.Body.String())
	}

	return body.Error.Code
}

func newTestContext(method string, origin string) *gin.Context {
	ginContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginContext.Request = httptest.NewRequest(method, "http://"+testAPIHost+"/probe", nil)
	if origin != "" {
		ginContext.Request.Header.Set("Origin", origin)
	}

	return ginContext
}

func TestCheckOrigin(t *testing.T) {
	handler := &Handler{allowedOrigin: testAllowedOrigin}

	cases := []struct {
		name   string
		method string
		origin string
		want   error
	}{
		{"write without Origin (curl, MCP)", http.MethodPost, "", nil},
		{"write from the frontend", http.MethodPost, testAllowedOrigin, nil},
		{"write from the API itself (Swagger UI)", http.MethodPost, "http://" + testAPIHost, nil},
		{"write from another site", http.MethodPost, "http://evil.test", httpx.ErrForbidden},
		{"delete from another site", http.MethodDelete, "http://evil.test", httpx.ErrForbidden},
		{"read from another site", http.MethodGet, "http://evil.test", nil},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := handler.checkOrigin(newTestContext(testCase.method, testCase.origin))
			if !errors.Is(err, testCase.want) {
				t.Fatalf("checkOrigin = %v, want %v", err, testCase.want)
			}
		})
	}
}

// The middleware itself refuses a write from another site before it lets public routes through,
// so login and register stay protected even if the CORS layer changes.
func TestAuthenticateChecksOriginBeforePublicRoutes(t *testing.T) {
	authenticate := NewHandler(&Service{}, testAllowedOrigin).Authenticate()

	// A test context has no matched route (empty path), which is in publicRoutes.
	foreign := newTestContext(http.MethodPost, "http://evil.test")
	authenticate(foreign)

	if !foreign.IsAborted() || !errors.Is(foreign.Errors.Last(), httpx.ErrForbidden) {
		t.Fatal("a write from another site must be refused before the public-route shortcut")
	}

	trusted := newTestContext(http.MethodPost, testAllowedOrigin)
	authenticate(trusted)

	if trusted.IsAborted() {
		t.Fatal("a write from the frontend must pass on a public route")
	}
}

// Through the whole router (CORS, then Authenticate): a foreign login or register never reaches the handler.
// An allowed request does, and gets 400 for its empty body, so no database is needed.
func TestOriginOnPublicRoutes(t *testing.T) {
	router := newTestRouter(NewHandler(&Service{}, testAllowedOrigin))

	for _, path := range []string{"/auth/login", "/auth/register"} {
		recorder := sendRequest(router, http.MethodPost, path, "Origin", "http://evil.test")
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("%s from another site = %d, want 403", path, recorder.Code)
		}

		for _, origin := range []string{testAllowedOrigin, "http://" + testAPIHost, ""} {
			recorder = sendRequest(router, http.MethodPost, path, "Origin", origin)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("%s with Origin %q = %d, want it to reach the handler (400)", path, origin, recorder.Code)
			}
		}
	}
}

// The email length is checked when the body is read, so no database is needed.
func TestLoginEmailTooLong(t *testing.T) {
	router := newTestRouter(NewHandler(&Service{}, testAllowedOrigin))
	email := strings.Repeat("a", 255-len("@example.test")) + "@example.test"
	body := `{"email":"` + email + `","password":"whatever"}`

	request := httptest.NewRequest(http.MethodPost, "http://"+testAPIHost+"/auth/login", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("login with a 255-character email = %d, want 400", recorder.Code)
	}
}

func TestParseBearer(t *testing.T) {
	cases := []struct {
		header string
		token  string
		ok     bool
	}{
		{"Bearer nod_abc", "nod_abc", true},
		{"bearer nod_abc", "nod_abc", true},
		{"BEARER   nod_abc  ", "nod_abc", true},
		{"Basic nod_abc", "", false},
		{"Bearer", "", false},
		{"Bearer   ", "", false},
		{"nod_abc", "", false},
	}

	for _, testCase := range cases {
		token, ok := parseBearer(testCase.header)
		if token != testCase.token || ok != testCase.ok {
			t.Fatalf("parseBearer(%q) = %q, %v; want %q, %v", testCase.header, token, ok, testCase.token, testCase.ok)
		}
	}
}

// Tokens reach the docs API and the list of workspaces, nothing about the account or workspace management.
func TestAllowsToken(t *testing.T) {
	allowed := [][2]string{
		{http.MethodGet, "/workspaces"},
		{http.MethodGet, "/workspaces/:workspaceId/tree"},
		{http.MethodPut, "/docs/:id"},
		{http.MethodPost, "/workspaces/:workspaceId/docs/export"},
	}
	refused := [][2]string{
		{http.MethodGet, "/me"},
		{http.MethodPost, "/tokens"},
		{http.MethodPost, "/auth/logout"},
		{http.MethodPost, "/workspaces"},
		{http.MethodDelete, "/workspaces/:workspaceId"},
		{http.MethodGet, "/workspaces/:workspaceId/members"},
		{http.MethodGet, "/probe"},
	}

	for _, route := range allowed {
		if !AllowsToken(route[0], route[1]) {
			t.Fatalf("%s %s must accept a token", route[0], route[1])
		}
	}

	for _, route := range refused {
		if AllowsToken(route[0], route[1]) {
			t.Fatalf("%s %s must refuse a token", route[0], route[1])
		}
	}
}

// These requests are refused before any database lookup, so the service needs no database.
func TestAuthenticateWithoutValidCredentials(t *testing.T) {
	router := newTestRouter(NewHandler(&Service{}, testAllowedOrigin))

	cases := []struct {
		name    string
		headers []string
	}{
		{"no credentials", nil},
		{"empty session cookie", []string{"Cookie", sessionCookieName + "="}},
		{"not a Bearer header", []string{"Authorization", "Basic abc"}},
		{"Bearer value that is not a token", []string{"Authorization", "Bearer session-value"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := sendRequest(router, http.MethodGet, "/probe", testCase.headers...)

			if recorder.Code != http.StatusUnauthorized || getErrorCode(t, recorder) != "unauthenticated" {
				t.Fatalf("got %d %q, want 401 unauthenticated", recorder.Code, recorder.Body.String())
			}
		})
	}

	recorder := sendRequest(router, http.MethodGet, "/health")
	if recorder.Code != http.StatusOK {
		t.Fatalf("/health is public, got %d", recorder.Code)
	}
}
