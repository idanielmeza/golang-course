package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

// OAuth2Provider represents an OAuth2 provider
type OAuth2Provider string

const (
	ProviderGoogle OAuth2Provider = "google"
	ProviderGitHub OAuth2Provider = "github"
)

// OAuth2User represents user information from OAuth2 provider
type OAuth2User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Picture   string `json:"picture"`
	Provider  string `json:"provider"`
}

// OAuth2Manager manages OAuth2 providers
type OAuth2Manager struct {
	configs map[OAuth2Provider]*oauth2.Config
}

// NewOAuth2Manager creates a new OAuth2 manager
func NewOAuth2Manager() *OAuth2Manager {
	return &OAuth2Manager{
		configs: make(map[OAuth2Provider]*oauth2.Config),
	}
}

// RegisterProvider registers an OAuth2 provider
func (m *OAuth2Manager) RegisterProvider(provider OAuth2Provider, config *oauth2.Config) {
	m.configs[provider] = config
}

// SetupProviders sets up OAuth2 providers
func (m *OAuth2Manager) SetupProviders(googleClientID, googleSecret, githubClientID, githubSecret, baseURL string) {
	// Google OAuth2
	if googleClientID != "" && googleSecret != "" {
		m.RegisterProvider(ProviderGoogle, &oauth2.Config{
			ClientID:     googleClientID,
			ClientSecret: googleSecret,
			RedirectURL:  fmt.Sprintf("%s/auth/oauth/google/callback", baseURL),
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		})
	}

	// GitHub OAuth2
	if githubClientID != "" && githubSecret != "" {
		m.RegisterProvider(ProviderGitHub, &oauth2.Config{
			ClientID:     githubClientID,
			ClientSecret: githubSecret,
			RedirectURL:  fmt.Sprintf("%s/auth/oauth/github/callback", baseURL),
			Scopes:       []string{"user:email"},
			Endpoint:     github.Endpoint,
		})
	}
}

// GetAuthURL returns the authorization URL for a provider
func (m *OAuth2Manager) GetAuthURL(provider OAuth2Provider, state string) (string, error) {
	config, ok := m.configs[provider]
	if !ok {
		return "", fmt.Errorf("provider %s not configured", provider)
	}

	return config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// ExchangeCode exchanges an authorization code for tokens
func (m *OAuth2Manager) ExchangeCode(ctx context.Context, provider OAuth2Provider, code string) (*oauth2.Token, error) {
	config, ok := m.configs[provider]
	if !ok {
		return nil, fmt.Errorf("provider %s not configured", provider)
	}

	token, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}

	return token, nil
}

// GetUserInfo retrieves user information from the provider
func (m *OAuth2Manager) GetUserInfo(ctx context.Context, provider OAuth2Provider, token *oauth2.Token) (*OAuth2User, error) {
	switch provider {
	case ProviderGoogle:
		return m.getGoogleUserInfo(ctx, token)
	case ProviderGitHub:
		return m.getGitHubUserInfo(ctx, token)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

// getGoogleUserInfo retrieves user info from Google
func (m *OAuth2Manager) getGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*OAuth2User, error) {
	config := m.configs[ProviderGoogle]
	client := config.Client(ctx, token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, fmt.Errorf("get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}

	var googleUser struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		return nil, fmt.Errorf("decode user info: %w", err)
	}

	return &OAuth2User{
		ID:       googleUser.ID,
		Email:    googleUser.Email,
		Name:     googleUser.Name,
		Picture:  googleUser.Picture,
		Provider: string(ProviderGoogle),
	}, nil
}

// getGitHubUserInfo retrieves user info from GitHub
func (m *OAuth2Manager) getGitHubUserInfo(ctx context.Context, token *oauth2.Token) (*OAuth2User, error) {
	config := m.configs[ProviderGitHub]
	client := config.Client(ctx, token)

	// Get user info
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, fmt.Errorf("get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}

	var githubUser struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&githubUser); err != nil {
		return nil, fmt.Errorf("decode user info: %w", err)
	}

	// If email is not public, get it from emails endpoint
	if githubUser.Email == "" {
		email, err := m.getGitHubPrimaryEmail(client)
		if err != nil {
			return nil, fmt.Errorf("get primary email: %w", err)
		}
		githubUser.Email = email
	}

	// Use login as name if name is empty
	if githubUser.Name == "" {
		githubUser.Name = githubUser.Login
	}

	return &OAuth2User{
		ID:       fmt.Sprintf("%d", githubUser.ID),
		Email:    githubUser.Email,
		Name:     githubUser.Name,
		Picture:  githubUser.AvatarURL,
		Provider: string(ProviderGitHub),
	}, nil
}

// getGitHubPrimaryEmail gets the primary email from GitHub
func (m *OAuth2Manager) getGitHubPrimaryEmail(client *http.Client) (string, error) {
	resp, err := client.Get("https://api.github.com/user/emails")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	// Find primary verified email
	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}

	// Fallback to first verified email
	for _, email := range emails {
		if email.Verified {
			return email.Email, nil
		}
	}

	return "", fmt.Errorf("no verified email found")
}

// RefreshToken refreshes an OAuth2 token
func (m *OAuth2Manager) RefreshToken(ctx context.Context, provider OAuth2Provider, refreshToken string) (*oauth2.Token, error) {
	config, ok := m.configs[provider]
	if !ok {
		return nil, fmt.Errorf("provider %s not configured", provider)
	}

	token := &oauth2.Token{
		RefreshToken: refreshToken,
		Expiry:       time.Now().Add(-time.Hour), // Force refresh
	}

	tokenSource := config.TokenSource(ctx, token)
	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("refresh token: %w", err)
	}

	return newToken, nil
}