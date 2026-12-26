package platform

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"encr.dev/internal/conf"
)

const (
	fakeAuthKey      = "ena_FAKE_AUTH_KEY_FOR_TEST"
	fakeAccessToken  = "FAKE_ACCESS_TOKEN_FOR_TEST"
	fakeRefreshToken = "FAKE_REFRESH_TOKEN_FOR_TEST"
	fakeHeaderSecret = "FAKE_HEADER_SECRET_FOR_TEST"
)

func captureTrace(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Logger
	log.Logger = zerolog.New(&buf).Level(zerolog.TraceLevel)
	t.Cleanup(func() { log.Logger = old })
	return &buf
}

func TestLoginTraceDoesNotLogSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"data":{"token":{"access_token":"` + fakeAccessToken + `","refresh_token":"` + fakeRefreshToken + `"}}}`))
	}))
	defer srv.Close()

	oldURL := conf.APIBaseURL
	conf.APIBaseURL = srv.URL
	defer func() { conf.APIBaseURL = oldURL }()

	buf := captureTrace(t)
	resp, err := ExchangeAuthKey(context.Background(), &ExchangeAuthKeyParams{AuthKey: fakeAuthKey})
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || resp.Token == nil || resp.Token.AccessToken != fakeAccessToken {
		t.Fatalf("response not decoded as expected: %+v", resp)
	}

	out := buf.String()
	if !strings.Contains(out, "/login/auth-key") {
		t.Fatalf("expected trace output for the request, got %q", out)
	}
	for _, secret := range []string{fakeAuthKey, fakeAccessToken, fakeRefreshToken} {
		if strings.Contains(out, secret) {
			t.Errorf("trace output leaks secret %q: %s", secret, out)
		}
	}
}

func TestTraceBodyRedactsAuthPaths(t *testing.T) {
	for _, path := range []string{"/login/auth-key", "/login/oauth:exchange-token", "/login/oauth:refresh-token"} {
		if got := traceBody(path, map[string]string{"auth_key": fakeAuthKey}); got != redacted {
			t.Errorf("traceBody(%q) = %v, want redacted", path, got)
		}
	}
	if got := traceBody("/apps", "x"); got != "x" {
		t.Errorf("non-auth path should not be redacted, got %v", got)
	}
}

func TestHeaderNamesOmitsValues(t *testing.T) {
	names := headerNames(map[string]string{"Authorization": "Bearer " + fakeHeaderSecret, "X-A": fakeHeaderSecret})
	if strings.Contains(strings.Join(names, ","), fakeHeaderSecret) || len(names) != 2 {
		t.Errorf("unexpected header names: %v", names)
	}
}
