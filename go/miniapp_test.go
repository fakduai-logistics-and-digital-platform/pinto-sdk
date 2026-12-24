package pinto

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnvironmentHosts(t *testing.T) {
	const (
		prodSSO = "https://api.pinto-app.com"
		prodAPI = "https://developers.pinto-app.com"
		devSSO  = "https://api-dev.pinto-app.com"
		devAPI  = "https://developers-pinto-backend.pinto-thai.workers.dev"
	)
	tests := []struct {
		name             string
		cfg              Config
		wantSSO, wantAPI string
		wantErr          bool
	}{
		{name: "defaults to production", wantSSO: prodSSO, wantAPI: prodAPI},
		{name: "development", cfg: Config{Environment: EnvironmentDevelopment}, wantSSO: devSSO, wantAPI: devAPI},
		{name: "override wins per host", cfg: Config{Environment: EnvironmentDevelopment, SSOBaseURL: "http://localhost:9/"}, wantSSO: "http://localhost:9", wantAPI: devAPI},
		{name: "unknown environment", cfg: Config{Environment: "staging"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.ClientID, tt.cfg.RedirectURI = "id", "http://localhost/cb"
			client, err := New(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if client.config.SSOBaseURL != tt.wantSSO || client.config.APIBaseURL != tt.wantAPI {
				t.Errorf("hosts = %s, %s", client.config.SSOBaseURL, client.config.APIBaseURL)
			}
		})
	}
}

func TestGetMiniApp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/api/v1/mini-apps/lookup/pinto-app_x":
			w.Write([]byte(`{"ok":true,"data":{"app_id":"pinto-app_x","name":"Demo","bot_id":null,"scopes":["openid"],"is_active":true}}`))
		case "/api/v1/mini-apps/lookup/a%2Fb":
			w.Write([]byte(`{"ok":true,"data":{"app_id":"a/b","name":"Demo"}}`))
		case "/api/v1/mini-apps/lookup/rejected":
			w.Write([]byte(`{"ok":false,"error":"app disabled"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := New(Config{ClientID: "pinto-app_x", RedirectURI: "http://localhost/cb", APIBaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct{ name, appID, wantID, wantErr string }{
		{name: "defaults to client id", wantID: "pinto-app_x"},
		{name: "escapes app id", appID: "a/b", wantID: "a/b"},
		{name: "not found", appID: "missing", wantErr: "404"},
		{name: "error envelope", appID: "rejected", wantErr: "app disabled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, err := client.GetMiniApp(context.Background(), tt.appID)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if app.AppID != tt.wantID {
				t.Errorf("AppID = %q, want %q", app.AppID, tt.wantID)
			}
		})
	}
}
