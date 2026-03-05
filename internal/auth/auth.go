package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Token represents a stored GitHub access token
type Token struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	Scope       string    `json:"scope"`
	CreatedAt   time.Time `json:"created_at"`
}

// Manager handles authentication with GitHub
type Manager struct {
	tokenPath string
}

// NewManager creates a new auth manager
func NewManager() *Manager {
	configDir, _ := os.UserConfigDir()
	tokenPath := filepath.Join(configDir, "copilot-quota-tray", "token.json")
	return &Manager{
		tokenPath: tokenPath,
	}
}

// LoadToken loads a stored token from disk
func (m *Manager) LoadToken() (*Token, error) {
	data, err := os.ReadFile(m.tokenPath)
	if err != nil {
		return nil, err
	}
	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// SaveToken saves a token to disk
func (m *Manager) SaveToken(token *Token) error {
	dir := filepath.Dir(m.tokenPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.tokenPath, data, 0600)
}

// DeleteToken removes the stored token
func (m *Manager) DeleteToken() error {
	return os.Remove(m.tokenPath)
}

// CreateTokenFromPAT creates a Token from a personal access token string
func CreateTokenFromPAT(pat string) *Token {
	return &Token{
		AccessToken: pat,
		TokenType:   "bearer",
		Scope:       "fine-grained",
		CreatedAt:   time.Now(),
	}
}

// ValidateToken checks if the token is still valid by making a simple API call.
// Returns the username on success.
func (m *Manager) ValidateToken(token *Token) (string, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("token validation failed with status %d", resp.StatusCode)
	}

	var user struct {
		Login string `json:"login"`
	}
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &user); err != nil {
		return "", err
	}

	return user.Login, nil
}
