package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vald3mare/rudstock-platform/httpx"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRequireAdmin(t *testing.T) {
	const userID = "7e3a2380-af18-4af4-9f4f-714aaec051dd"
	for _, tc := range []struct {
		name       string
		bearer     string
		authStatus int
		authBody   string
		wantStatus int
		wantSlug   string
	}{
		{
			name: "missing token", wantStatus: http.StatusUnauthorized, wantSlug: "unauthorized",
		},
		{
			name: "invalid token", bearer: "Bearer token", authStatus: http.StatusUnauthorized,
			authBody: `{"slug":"invalid-token"}`, wantStatus: http.StatusUnauthorized, wantSlug: "invalid-token",
		},
		{
			name: "expired token", bearer: "Bearer token", authStatus: http.StatusUnauthorized,
			authBody: `{"slug":"token-expired"}`, wantStatus: http.StatusUnauthorized, wantSlug: "token-expired",
		},
		{
			name: "customer", bearer: "Bearer token", authStatus: http.StatusOK,
			authBody:   `{"user_id":"` + userID + `","role":"customer"}`,
			wantStatus: http.StatusForbidden, wantSlug: "forbidden",
		},
		{
			name: "admin", bearer: "bearer token", authStatus: http.StatusOK,
			authBody: `{"user_id":"` + userID + `","role":"admin"}`, wantStatus: http.StatusNoContent,
		},
		{
			name: "missing user ID", bearer: "Bearer token", authStatus: http.StatusOK,
			authBody: `{"role":"admin"}`, wantStatus: http.StatusServiceUnavailable, wantSlug: "auth-unavailable",
		},
		{
			name: "auth unavailable", bearer: "Bearer token",
			wantStatus: http.StatusServiceUnavailable, wantSlug: "auth-unavailable",
		},
		{
			name: "auth redirects", bearer: "Bearer token", authStatus: http.StatusTemporaryRedirect,
			wantStatus: http.StatusServiceUnavailable, wantSlug: "auth-unavailable",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := NewClient("http://auth.example")
			if err != nil {
				t.Fatal(err)
			}
			client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if tc.bearer == "" || r.Method != http.MethodGet ||
					r.URL.String() != "http://auth.example/auth/verify" ||
					r.Header.Get("Authorization") != "Bearer token" {
					t.Fatalf("unexpected verification request: %s %s", r.Method, r.URL)
				}
				if tc.authStatus == 0 {
					return nil, errors.New("connection failed")
				}
				return &http.Response{
					StatusCode: tc.authStatus,
					Header:     http.Header{"Location": {"http://other.example/"}},
					Body:       io.NopCloser(strings.NewReader(tc.authBody)),
				}, nil
			})

			req := httptest.NewRequest(http.MethodDelete, "/admin/cards/id", nil)
			req.Header.Set("Authorization", tc.bearer)
			req.Header.Set("X-User-Role", "admin")
			rec := httptest.NewRecorder()
			handlerCalled := false
			client.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				handlerCalled = true
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus || handlerCalled != (tc.wantStatus == http.StatusNoContent) {
				t.Fatalf("status = %d, handler called = %t, want status %d", rec.Code, handlerCalled, tc.wantStatus)
			}
			if tc.wantSlug != "" {
				var response httpx.ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Slug != tc.wantSlug {
					t.Fatalf("response = %s, want slug %q", rec.Body.String(), tc.wantSlug)
				}
			}
		})
	}
}
