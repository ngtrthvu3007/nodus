package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"go-nodus/internal/db"
)

const testOAuthClientID = "test-client"

// fakeProvider plays both kinds of provider: an OIDC token endpoint, and GitHub's API.
type fakeProvider struct {
	server        *httptest.Server
	userID        string
	email         string
	emailVerified bool
	// Read from the authorization URL, as a real provider would.
	nonce     string
	challenge string
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()

	fake := &fakeProvider{userID: "12345", email: newEmail(), emailVerified: true}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /token", func(writer http.ResponseWriter, request *http.Request) {
		isRightVerifier := buildCodeChallenge(request.FormValue("code_verifier")) == fake.challenge
		if request.FormValue("code") != "good" || !isRightVerifier {
			writeTestJSON(writer, map[string]any{"error": "bad_verification_code"})
			return
		}

		claims, _ := json.Marshal(map[string]any{
			"iss":            fake.server.URL,
			"aud":            testOAuthClientID,
			"sub":            fake.userID,
			"exp":            time.Now().Add(time.Minute).Unix(),
			"nonce":          fake.nonce,
			"email":          fake.email,
			"email_verified": fake.emailVerified,
		})
		writeTestJSON(writer, map[string]any{
			"access_token": "access",
			"id_token":     "e30." + base64.RawURLEncoding.EncodeToString(claims) + ".sig",
		})
	})
	mux.HandleFunc("GET /user", func(writer http.ResponseWriter, _ *http.Request) {
		writeTestJSON(writer, map[string]any{"id": json.Number(fake.userID), "login": "octo"})
	})
	mux.HandleFunc("GET /user/emails", func(writer http.ResponseWriter, _ *http.Request) {
		writeTestJSON(writer, []map[string]any{
			{"email": "other@example.test", "primary": false, "verified": true},
			{"email": fake.email, "primary": true, "verified": fake.emailVerified},
		})
	})

	fake.server = httptest.NewServer(mux)
	t.Cleanup(fake.server.Close)

	return fake
}

func writeTestJSON(writer http.ResponseWriter, body any) {
	_ = json.NewEncoder(writer).Encode(body)
}

func (fake *fakeProvider) settings() OAuthSettings {
	provider := oauthProvider{
		client:       OAuthClient{ID: testOAuthClientID, Secret: "secret"},
		authorizeURL: "https://provider.test/authorize",
		tokenURL:     fake.server.URL + "/token",
		apiURL:       fake.server.URL,
	}
	oidc := provider
	oidc.issuers = []string{fake.server.URL}

	return OAuthSettings{APIURL: "http://" + testAPIHost, providers: map[string]oauthProvider{
		ProviderGitHub: provider,
		ProviderGoogle: oidc,
		ProviderGitLab: oidc,
	}}
}

// approve is the user accepting at the provider: it returns what the browser brings back.
func (fake *fakeProvider) approve(t *testing.T, started startedFlow) callbackParams {
	t.Helper()

	authorization, err := url.Parse(started.authorizationURL)
	if err != nil {
		t.Fatalf("authorization URL: %v", err)
	}

	query := authorization.Query()
	fake.nonce = query.Get("nonce")
	fake.challenge = query.Get("code_challenge")

	return callbackParams{Code: "good", State: query.Get("state"), flowCookie: started.flowCookie}
}

func (fake *fakeProvider) signIn(t *testing.T, service *Service, providerName string) (finishedFlow, error) {
	t.Helper()

	started, err := service.StartOAuth(providerName, "")
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	return service.FinishOAuth(context.Background(), providerName, fake.approve(t, started), testClient)
}

func newOAuthTestService(t *testing.T) (*Service, *fakeProvider) {
	t.Helper()

	service := newTestService(t, newLimiters(100, 100))
	fake := newFakeProvider(t)
	fake.userID = strings.Repeat("9", 6) + time.Now().Format("150405000")
	service.oauth = fake.settings()

	return service, fake
}

// newOAuthServiceWithoutDB is for what fails, or answers, before any query; these tests run in CI.
func newOAuthServiceWithoutDB(t *testing.T) (*Service, *fakeProvider) {
	t.Helper()

	fake := newFakeProvider(t)

	return NewService(
		nil,
		newLimiters(100, 100),
		NewPasswordHasher(1),
		EmailSettings{AppURL: testAllowedOrigin},
		fake.settings(),
	), fake
}

func TestOAuthRedirect(t *testing.T) {
	service, _ := newOAuthServiceWithoutDB(t)

	for _, redirect := range []string{"", testAllowedOrigin + "/settings/tokens?a=b"} {
		_, err := service.StartOAuth(ProviderGitHub, redirect)
		if err != nil {
			t.Errorf("redirect %q: %v", redirect, err)
		}
	}

	refused := []string{
		"https://evil.test/",
		"//evil.test/",
		"/settings",
		testAllowedOrigin + ".evil.test/",
		"http://app.test@evil.test/",
		"http://user@app.test/",
		"javascript:alert(1)",
	}
	for _, redirect := range refused {
		_, err := service.StartOAuth(ProviderGitHub, redirect)
		if err != errInvalidRedirect {
			t.Errorf("redirect %q: err = %v, want errInvalidRedirect", redirect, err)
		}
	}

	_, err := service.StartOAuth("unknown", "")
	if err != errProviderNotFound {
		t.Errorf("unknown provider: err = %v", err)
	}
}

func TestOAuthStateRefused(t *testing.T) {
	service, fake := newOAuthServiceWithoutDB(t)

	started, err := service.StartOAuth(ProviderGitHub, "")
	if err != nil {
		t.Fatal(err)
	}
	good := fake.approve(t, started)

	expiredCookie, err := buildSignedCookie(
		oauthFlow{Provider: ProviderGitHub, State: good.State, ExpiresAt: time.Now().Unix() - 1},
		flowCookiePurpose,
		service.cookieKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	// A user writing their own cookie, to link a provider to someone else's account.
	forgedCookie, err := buildSignedCookie(
		oauthFlow{
			Provider:  ProviderGitHub,
			State:     good.State,
			Kind:      flowLink,
			UserID:    uuid.New(),
			ExpiresAt: time.Now().Add(time.Minute).Unix(),
		},
		flowCookiePurpose,
		[]byte("another key"),
	)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		provider string
		params   callbackParams
	}{
		"wrong state":    {ProviderGitHub, callbackParams{Code: "good", State: "wrong", flowCookie: good.flowCookie}},
		"no cookie":      {ProviderGitHub, callbackParams{Code: "good", State: good.State}},
		"nothing at all": {ProviderGitHub, callbackParams{}},
		"expired":        {ProviderGitHub, callbackParams{Code: "good", State: good.State, flowCookie: expiredCookie}},
		"forged":         {ProviderGitHub, callbackParams{Code: "good", State: good.State, flowCookie: forgedCookie}},
		"other provider": {ProviderGoogle, good},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := service.FinishOAuth(context.Background(), test.provider, test.params, testClient)
			if err != errInvalidState {
				t.Errorf("err = %v, want errInvalidState", err)
			}
		})
	}
}

func TestOAuthRoutesWithoutDB(t *testing.T) {
	service, _ := newOAuthServiceWithoutDB(t)
	router := newTestRouter(NewHandler(service, testAllowedOrigin))

	recorder := sendRequest(router, http.MethodGet, "/auth/github/start")
	if recorder.Code != http.StatusFound {
		t.Fatalf("start = %d, want 302", recorder.Code)
	}

	if !strings.HasPrefix(recorder.Header().Get("Location"), "https://provider.test/authorize?") {
		t.Errorf("Location = %q", recorder.Header().Get("Location"))
	}

	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].MaxAge != 600 {
		t.Errorf("cookies = %v, want one HttpOnly Secure cookie of 10 minutes", cookies)
	}

	recorder = sendRequest(router, http.MethodGet, "/auth/github/callback?code=good&state=wrong")
	location := recorder.Header().Get("Location")
	if recorder.Code != http.StatusFound || location != testAllowedOrigin+"/login?error=invalid_state" {
		t.Errorf("callback = %d to %q", recorder.Code, location)
	}

	for _, path := range []string{"/auth/github/link", "/auth/github/unlink", "/auth/github/reauth"} {
		recorder = sendRequest(router, http.MethodPost, path)
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("%s without a session = %d, want 401", path, recorder.Code)
		}
	}
}

func TestIDTokenClaims(t *testing.T) {
	now := time.Now()
	provider := oauthProvider{client: OAuthClient{ID: testOAuthClientID}, issuers: []string{"https://issuer.test"}}

	parse := func(name string, value any) error {
		claims := map[string]any{
			"iss":   "https://issuer.test",
			"aud":   testOAuthClientID,
			"sub":   "1",
			"nonce": "nonce",
			"exp":   now.Add(time.Minute).Unix(),
		}
		if name != "" {
			claims[name] = value
		}
		payload, _ := json.Marshal(claims)
		_, err := provider.parseIDToken("e30."+base64.RawURLEncoding.EncodeToString(payload)+".sig", "nonce", now)

		return err
	}

	if err := parse("", nil); err != nil {
		t.Fatalf("valid token: %v", err)
	}

	wrong := map[string]any{"iss": "https://evil.test", "aud": "other", "sub": "", "nonce": "other", "exp": now.Unix()}
	for name, value := range wrong {
		if parse(name, value) == nil {
			t.Errorf("wrong %s is accepted", name)
		}
	}
}

func TestIDTokenEmailVerified(t *testing.T) {
	provider := NewOAuthSettings("", map[string]OAuthClient{ProviderGoogle: {ID: testOAuthClientID}}).
		providers[ProviderGoogle]

	for claim, want := range map[string]bool{"true": true, "\"true\"": true, "false": false, "null": false} {
		payload := `{"iss":"accounts.google.com","aud":"test-client","sub":"1","nonce":"n","exp":9999999999,` +
			`"email":"A@Example.test","email_verified":` + claim + "}"

		identity, err := provider.parseIDToken(
			"e30."+base64.RawURLEncoding.EncodeToString([]byte(payload))+".sig",
			"n",
			time.Now(),
		)
		if err != nil || identity.emailVerified != want || identity.email != "a@example.test" {
			t.Errorf("email_verified %s = %+v, %v", claim, identity, err)
		}
	}
}

// The two signed cookies share a key: one must never pass for the other.
func TestSignedCookiePurpose(t *testing.T) {
	service, _ := newOAuthServiceWithoutDB(t)
	caller := sessionCaller{userID: uuid.New(), sessionID: uuid.New()}
	now := time.Now()
	proof := reauthProof{UserID: caller.userID, SessionID: caller.sessionID, ExpiresAt: now.Unix() + 60}

	check := func(purpose string, at time.Time) error {
		cookie, err := buildSignedCookie(proof, purpose, service.cookieKey)
		if err != nil {
			t.Fatal(err)
		}
		caller.reauthCookie = cookie

		return service.checkReauthProof(caller, at)
	}

	if err := check(reauthCookiePurpose, now); err != nil {
		t.Errorf("valid proof: %v", err)
	}
	if err := check(flowCookiePurpose, now); err != errReauthRequired {
		t.Errorf("flow cookie as proof: err = %v", err)
	}
	if err := check(reauthCookiePurpose, now.Add(time.Minute)); err != errReauthRequired {
		t.Errorf("expired proof: err = %v", err)
	}
}

func TestOAuthSignIn(t *testing.T) {
	for _, providerName := range []string{ProviderGitHub, ProviderGoogle, ProviderGitLab} {
		t.Run(providerName, func(t *testing.T) {
			service, fake := newOAuthTestService(t)
			ctx := context.Background()

			first, err := fake.signIn(t, service, providerName)
			if err != nil {
				t.Fatalf("first sign-in: %v", err)
			}

			principal, err := service.ResolveSession(ctx, first.sessionToken)
			if err != nil || !principal.EmailVerified {
				t.Fatalf("session = %+v, %v", principal, err)
			}

			user, err := service.GetUser(ctx, principal.UserID)
			if err != nil || user.Email != fake.email || len(user.Workspaces) != 1 ||
				!user.Workspaces[0].IsPersonalWorkspace {
				t.Fatalf("user = %+v, %v", user, err)
			}

			// The email changed at the provider: the account is found by the provider's id.
			fake.email = newEmail()
			second, err := fake.signIn(t, service, providerName)
			if err != nil {
				t.Fatalf("second sign-in: %v", err)
			}

			again, err := service.ResolveSession(ctx, second.sessionToken)
			if err != nil || again.UserID != principal.UserID {
				t.Fatalf("second sign-in is another account: %+v, %v", again, err)
			}
		})
	}
}

func TestOAuthNewAccountRefused(t *testing.T) {
	service, fake := newOAuthTestService(t)
	user := registerTestUser(t, service, fake.email)

	finished, err := fake.signIn(t, service, ProviderGitHub)
	if err != errAccountExists || finished.redirectURL != testAllowedOrigin+"/login" {
		t.Fatalf("existing email = %+v, %v; want errAccountExists on the sign-in page", finished, err)
	}

	if countIdentities(t, service, user.ID) != 0 {
		t.Error("the provider was linked to the existing account")
	}

	fake.email, fake.emailVerified = newEmail(), false
	_, err = fake.signIn(t, service, ProviderGitHub)
	if err != errEmailUnverified {
		t.Errorf("unverified email: err = %v, want errEmailUnverified", err)
	}

	// GitLab leaves the email out when it is not public.
	fake.email = ""
	_, err = fake.signIn(t, service, ProviderGitLab)
	if err != errEmailMissing {
		t.Errorf("no email: err = %v, want errEmailMissing", err)
	}
}

func countIdentities(t *testing.T, service *Service, userID uuid.UUID) int64 {
	t.Helper()

	var count int64
	err := service.db.Model(&db.UserIdentity{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		t.Fatalf("count identities: %v", err)
	}

	return count
}

// link goes through the whole link flow in the browser of client.
func (fake *fakeProvider) link(
	t *testing.T,
	service *Service,
	providerName string,
	caller sessionCaller,
	password string,
	client clientInfo,
) error {
	t.Helper()

	ctx := context.Background()

	started, err := service.StartLink(ctx, caller, providerName, linkProviderRequest{Password: password})
	if err != nil {
		return err
	}

	_, err = service.FinishOAuth(ctx, providerName, fake.approve(t, started), client)

	return err
}

func TestOAuthLink(t *testing.T) {
	service, fake := newOAuthTestService(t)
	ctx := context.Background()

	email := newEmail()
	user := registerTestUser(t, service, email)
	caller := sessionCaller{userID: user.ID}

	session, err := login(service, email, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	client := clientInfo{IP: testClient.IP, previousSessionToken: session.sessionToken}

	if err = fake.link(t, service, ProviderGitHub, caller, "wrong", client); err != errInvalidPassword {
		t.Fatalf("wrong password: err = %v", err)
	}
	if err = fake.link(t, service, ProviderGitHub, caller, "", client); err != errPasswordRequired {
		t.Fatalf("no password: err = %v", err)
	}
	if err = fake.link(t, service, ProviderGitHub, caller, testPassword, testClient); err != errUnauthenticated {
		t.Fatalf("link without a session: err = %v", err)
	}

	other, err := service.Register(ctx, registerRequest{Email: newEmail(), Password: testPassword}, testClient)
	if err != nil {
		t.Fatal(err)
	}
	otherClient := clientInfo{previousSessionToken: other.sessionToken}
	if err = fake.link(t, service, ProviderGitHub, caller, testPassword, otherClient); err != errInvalidState {
		t.Fatalf("link from another account: err = %v", err)
	}

	for range 2 {
		if err = fake.link(t, service, ProviderGitHub, caller, testPassword, client); err != nil {
			t.Fatalf("link: %v", err)
		}
	}
	if countIdentities(t, service, user.ID) != 1 {
		t.Error("linking the same provider account twice must keep one identity")
	}

	otherCaller := sessionCaller{userID: other.user.ID}
	if err = fake.link(t, service, ProviderGitHub, otherCaller, testPassword, otherClient); err != errIdentityTaken {
		t.Errorf("on a second user: err = %v, want errIdentityTaken", err)
	}

	linkedID := fake.userID
	fake.userID = linkedID + "1"
	if err = fake.link(t, service, ProviderGitHub, caller, testPassword, client); err != errProviderLinked {
		t.Errorf("second GitHub account: err = %v, want errProviderLinked", err)
	}
	fake.userID = linkedID

	methods, err := service.ListSignInMethods(ctx, user.ID)
	if err != nil || !methods.HasPassword || len(methods.Providers) != 3 || !methods.Providers[0].Linked ||
		methods.Providers[1].Linked {
		t.Errorf("methods = %+v, %v", methods, err)
	}

	unlink := unlinkProviderRequest{Password: testPassword}
	if err = service.UnlinkProvider(ctx, caller, ProviderGitHub, unlink); err != nil {
		t.Fatalf("unlink: %v", err)
	}
	if err = service.UnlinkProvider(ctx, caller, ProviderGitHub, unlink); err != errProviderNotLinked {
		t.Errorf("unlink twice: err = %v, want errProviderNotLinked", err)
	}
}

// An account made with GitHub has no password: signing in again at GitHub lets it link Google and make a token.
func TestOAuthAccountWithoutPassword(t *testing.T) {
	service, fake := newOAuthTestService(t)
	ctx := context.Background()

	signedIn, err := fake.signIn(t, service, ProviderGitHub)
	if err != nil {
		t.Fatal(err)
	}
	principal, err := service.ResolveSession(ctx, signedIn.sessionToken)
	if err != nil {
		t.Fatal(err)
	}
	client := clientInfo{previousSessionToken: signedIn.sessionToken}
	caller := sessionCaller{userID: principal.UserID, sessionID: principal.SessionID}

	if err = fake.link(t, service, ProviderGoogle, caller, "", client); err != errReauthRequired {
		t.Fatalf("link before reauth: err = %v", err)
	}

	// A provider account nobody linked proves nothing.
	githubID := fake.userID
	fake.userID = githubID + "1"
	if _, err = fake.reauth(t, service, caller, client); err != errProviderNotLinked {
		t.Fatalf("reauth with another GitHub account: err = %v", err)
	}
	fake.userID = githubID

	caller.reauthCookie, err = fake.reauth(t, service, caller, client)
	if err != nil {
		t.Fatalf("reauth: %v", err)
	}

	otherSession := caller
	otherSession.sessionID = uuid.New()
	if err = service.reauthenticate(ctx, otherSession, ""); err != errReauthRequired {
		t.Errorf("proof of another session: err = %v", err)
	}

	_, err = service.CreateToken(ctx, caller, createTokenRequest{Name: "cli", Scope: ScopeDocsRead})
	if err != nil {
		t.Errorf("create token: %v", err)
	}

	err = service.UnlinkProvider(ctx, caller, ProviderGitHub, unlinkProviderRequest{})
	if err != errLastSignInMethod || countIdentities(t, service, principal.UserID) != 1 {
		t.Fatalf("unlink the last method: err = %v, want it kept", err)
	}

	if err = fake.link(t, service, ProviderGoogle, caller, "", client); err != nil {
		t.Fatalf("link Google: %v", err)
	}
	if err = service.UnlinkProvider(ctx, caller, ProviderGitHub, unlinkProviderRequest{}); err != nil {
		t.Errorf("unlink GitHub with Google left: %v", err)
	}
}

func (fake *fakeProvider) reauth(
	t *testing.T,
	service *Service,
	caller sessionCaller,
	client clientInfo,
) (string, error) {
	t.Helper()

	started, err := service.StartReauth(caller, ProviderGitHub, reauthRequest{})
	if err != nil {
		t.Fatalf("start reauth: %v", err)
	}

	finished, err := service.FinishOAuth(context.Background(), ProviderGitHub, fake.approve(t, started), client)

	return finished.reauthCookie, err
}

// Someone who knew the password linked their own GitHub: the reset must shut them out.
func TestResetPasswordUnlinksProviders(t *testing.T) {
	service, fake := newOAuthTestService(t)
	ctx := context.Background()

	email := newEmail()
	user := registerTestUser(t, service, email)
	takeLinkToken(t, service, "/verify-email")
	session, err := login(service, email, testPassword)
	if err != nil {
		t.Fatal(err)
	}

	caller := sessionCaller{userID: user.ID}
	client := clientInfo{previousSessionToken: session.sessionToken}
	if err = fake.link(t, service, ProviderGitHub, caller, testPassword, client); err != nil {
		t.Fatal(err)
	}

	if err = service.ForgotPassword(ctx, forgotPasswordRequest{Email: email}, testClient); err != nil {
		t.Fatal(err)
	}
	request := resetPasswordRequest{
		Token:    takeLinkToken(t, service, "/reset-password"),
		Password: "another horse battery staple",
	}
	if err = service.ResetPassword(ctx, request); err != nil {
		t.Fatal(err)
	}

	fake.email = email
	if _, err = fake.signIn(t, service, ProviderGitHub); err != errAccountExists {
		t.Errorf("GitHub sign-in after the reset: err = %v, want errAccountExists", err)
	}
}
