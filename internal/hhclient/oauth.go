package hhclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuthTokenURL is the token endpoint for HeadHunter OAuth 2.0 (application / user tokens).
// See https://github.com/hhru/api/blob/master/docs/authorization.md
var OAuthTokenURL = "https://hh.ru/oauth/token"

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type"`
	ExpiresIn        int    `json:"expires_in"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// FetchApplicationAccessToken requests an application access token (grant_type=client_credentials).
// userAgent is sent as HH-User-Agent and User-Agent (required by hh API).
func FetchApplicationAccessToken(ctx context.Context, userAgent, clientID, clientSecret string) (accessToken string, expiresIn int, err error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return "", 0, fmt.Errorf("hh oauth: empty client_id or client_secret")
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, OAuthTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("HH-User-Agent", userAgent)
	req.Header.Set("User-Agent", userAgent)

	httpc := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpc.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, err
	}
	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", 0, fmt.Errorf("hh oauth: decode: %w; body=%s", err, truncate(string(body), 300))
	}
	if tr.Error != "" {
		return "", 0, fmt.Errorf("hh oauth: %s: %s", tr.Error, tr.ErrorDescription)
	}
	if tr.AccessToken == "" {
		return "", 0, fmt.Errorf("hh oauth: empty access_token (http %d): %s", resp.StatusCode, truncate(string(body), 300))
	}
	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("hh oauth: http %d: %s", resp.StatusCode, truncate(string(body), 300))
	}
	return tr.AccessToken, tr.ExpiresIn, nil
}
