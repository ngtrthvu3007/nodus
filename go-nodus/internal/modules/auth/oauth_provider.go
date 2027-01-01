package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	ProviderGitHub = "github"
	ProviderGoogle = "google"
	ProviderGitLab = "gitlab"

	providerTimeout          = 10 * time.Second
	maxProviderResponseBytes = 1 << 20
)

// OAuthClient is the app registered at a provider.
type OAuthClient struct {
	ID     string
	Secret string
}

// OAuthSettings is where providers send the browser back (APIURL) and which providers are on.
type OAuthSettings struct {
	APIURL    string
	providers map[string]oauthProvider
}

type oauthProvider struct {
	client       OAuthClient
	authorizeURL string
	tokenURL     string
	scope        string
	// issuers is set for OIDC providers, whose ID token says who signed in. GitHub has none: its API is asked instead.
	issuers []string
	apiURL  string
}

// oauthIdentity is who signed in at the provider. email is empty when the provider does not share it.
type oauthIdentity struct {
	provider       string
	providerUserID string
	email          string
	emailVerified  bool
}

// NewOAuthSettings turns on the providers whose client has an ID.
func NewOAuthSettings(apiURL string, clients map[string]OAuthClient) OAuthSettings {
	known := map[string]oauthProvider{
		ProviderGitHub: {
			authorizeURL: "https://github.com/login/oauth/authorize",
			tokenURL:     "https://github.com/login/oauth/access_token",
			scope:        "user:email",
			apiURL:       "https://api.github.com",
		},
		ProviderGoogle: {
			authorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
			tokenURL:     "https://oauth2.googleapis.com/token",
			scope:        "openid email",
			// Google documents both forms.
			issuers: []string{"https://accounts.google.com", "accounts.google.com"},
		},
		ProviderGitLab: {
			authorizeURL: "https://gitlab.com/oauth/authorize",
			tokenURL:     "https://gitlab.com/oauth/token",
			scope:        "openid email",
			issuers:      []string{"https://gitlab.com"},
		},
	}

	enabled := map[string]oauthProvider{}
	for name, provider := range known {
		if clients[name].ID != "" {
			provider.client = clients[name]
			enabled[name] = provider
		}
	}

	return OAuthSettings{APIURL: apiURL, providers: enabled}
}

func (settings OAuthSettings) getCallbackURL(providerName string) string {
	return settings.APIURL + "/auth/" + providerName + "/callback"
}

func (provider oauthProvider) isOIDC() bool {
	return len(provider.issuers) > 0
}

func (provider oauthProvider) buildAuthorizationURL(flow oauthFlow, callbackURL string) string {
	query := url.Values{
		"client_id":             {provider.client.ID},
		"redirect_uri":          {callbackURL},
		"response_type":         {"code"},
		"scope":                 {provider.scope},
		"state":                 {flow.State},
		"code_challenge":        {buildCodeChallenge(flow.Verifier)},
		"code_challenge_method": {"S256"},
	}
	if provider.isOIDC() {
		query.Set("nonce", flow.Nonce)
	}

	return provider.authorizeURL + "?" + query.Encode()
}

type tokenExchange struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
	Error       string `json:"error"`
}

// getIdentity trades the code of the callback for the provider's answer to "who signed in".
func (provider oauthProvider) getIdentity(
	ctx context.Context,
	flow oauthFlow,
	code string,
	callbackURL string,
) (oauthIdentity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {provider.client.ID},
		"client_secret": {provider.client.Secret},
		"code":          {code},
		"code_verifier": {flow.Verifier},
		"redirect_uri":  {callbackURL},
	}

	body := strings.NewReader(form.Encode())
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, provider.tokenURL, body)
	if err != nil {
		return oauthIdentity{}, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var exchange tokenExchange
	err = sendProviderRequest(request, &exchange)
	if err != nil {
		return oauthIdentity{}, err
	}

	// GitHub answers 200 with an error field for a bad code.
	if exchange.Error != "" {
		return oauthIdentity{}, fmt.Errorf("token exchange refused: %s", exchange.Error)
	}

	var identity oauthIdentity
	if provider.isOIDC() {
		identity, err = provider.parseIDToken(exchange.IDToken, flow.Nonce, time.Now())
	} else {
		identity, err = provider.getGitHubIdentity(ctx, exchange.AccessToken)
	}
	identity.provider = flow.Provider

	return identity, err
}

type idTokenClaims struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	Audience  string `json:"aud"`
	ExpiresAt int64  `json:"exp"`
	Nonce     string `json:"nonce"`
	Email     string `json:"email"`
	// true, or the string "true" as in Google's example.
	EmailVerified any `json:"email_verified"`
}

// parseIDToken checks the claims, not the signature: the token comes straight from the provider's token endpoint
// over TLS, which OpenID Connect Core 3.1.3.7 accepts in its place. Never pass it a token sent by a browser.
func (provider oauthProvider) parseIDToken(idToken string, nonce string, now time.Time) (oauthIdentity, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return oauthIdentity{}, errors.New("ID token is not a JWT")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("decode ID token: %w", err)
	}

	var claims idTokenClaims
	err = json.Unmarshal(payload, &claims)
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("read ID token claims: %w", err)
	}

	switch {
	case !slices.Contains(provider.issuers, claims.Issuer):
		return oauthIdentity{}, errors.New("ID token has another issuer")
	case claims.Audience != provider.client.ID:
		return oauthIdentity{}, errors.New("ID token is for another client")
	case now.Unix() >= claims.ExpiresAt:
		return oauthIdentity{}, errors.New("ID token has expired")
	case nonce == "" || claims.Nonce != nonce:
		return oauthIdentity{}, errors.New("ID token has another nonce")
	case claims.Subject == "":
		return oauthIdentity{}, errors.New("ID token has no subject")
	}

	return oauthIdentity{
		providerUserID: claims.Subject,
		email:          NormalizeEmail(claims.Email),
		emailVerified:  claims.EmailVerified == true || claims.EmailVerified == "true",
	}, nil
}

// getGitHubIdentity uses the numeric id: a username can be changed, then taken by someone else.
func (provider oauthProvider) getGitHubIdentity(ctx context.Context, accessToken string) (oauthIdentity, error) {
	var user struct {
		ID int64 `json:"id"`
	}
	err := getProviderJSON(ctx, provider.apiURL+"/user", accessToken, &user)
	if err != nil {
		return oauthIdentity{}, err
	}

	if user.ID == 0 {
		return oauthIdentity{}, errors.New("GitHub user has no id")
	}

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	err = getProviderJSON(ctx, provider.apiURL+"/user/emails", accessToken, &emails)
	if err != nil {
		return oauthIdentity{}, err
	}

	identity := oauthIdentity{providerUserID: strconv.FormatInt(user.ID, 10)}
	for _, email := range emails {
		if email.Primary {
			identity.email = NormalizeEmail(email.Email)
			identity.emailVerified = email.Verified
		}
	}

	return identity, nil
}

func getProviderJSON(ctx context.Context, address string, accessToken string, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)

	return sendProviderRequest(request, result)
}

func sendProviderRequest(request *http.Request, result any) error {
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "nodus")

	client := http.Client{Timeout: providerTimeout}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", request.URL.Host+request.URL.Path, response.StatusCode)
	}

	return json.NewDecoder(io.LimitReader(response.Body, maxProviderResponseBytes)).Decode(result)
}
