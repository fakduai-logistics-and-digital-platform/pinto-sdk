package pinto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// environmentHosts returns the default hosts, matching ENV_HOSTS in the TypeScript SDK
func environmentHosts(env Environment) (sso, api string, err error) {
	switch env {
	case "", EnvironmentProduction:
		return "https://api.pinto-app.com", "https://developers.pinto-app.com", nil
	case EnvironmentDevelopment:
		return "https://api-dev.pinto-app.com", "https://developers-pinto-backend.pinto-thai.workers.dev", nil
	default:
		return "", "", fmt.Errorf("pinto: unknown Environment %q", env)
	}
}

// GetMiniApp looks up a Mini App registration and its scopes.
// An empty appID looks up the configured ClientID.
func (c *Client) GetMiniApp(ctx context.Context, appID string) (*MiniAppRegistration, error) {
	if appID == "" {
		appID = c.config.ClientID
	}

	lookupURL := c.config.APIBaseURL + "/api/v1/mini-apps/lookup/" + url.PathEscape(appID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, lookupURL, nil)
	if err != nil {
		return nil, fmt.Errorf("pinto: failed to create mini app request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("pinto: mini app request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("pinto: failed to read mini app response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pinto: mini app %q could not be resolved (HTTP %d)", appID, resp.StatusCode)
	}

	var envelope struct {
		OK    bool                 `json:"ok"`
		Data  *MiniAppRegistration `json:"data"`
		Error string               `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("pinto: failed to decode mini app response from %s: %w", c.config.APIBaseURL, err)
	}
	if !envelope.OK || envelope.Data == nil {
		if envelope.Error != "" {
			return nil, errors.New("pinto: " + envelope.Error)
		}
		return nil, fmt.Errorf("pinto: mini app %q could not be resolved", appID)
	}

	return envelope.Data, nil
}
