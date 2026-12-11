package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// trackingHandler returns a handler that records whether it was invoked and a
// pointer to that flag. Each test gets its own flag, so the tests stay
// hermetic even though they all call t.Parallel() and run concurrently.
func trackingHandler() (http.Handler, *bool) {
	var called bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}), &called
}

func TestAuthHandler_NoTokenConfigured_PassesThrough(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: ""}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called, "handler should be called when no token is configured")
}

func TestAuthHandler_WithToken_MissingAuthHeader_Returns401(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "test-token-123"}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.False(t, *called, "handler should not be called without auth header")
}

func TestAuthHandler_WithToken_InvalidScheme_Returns401(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "test-token-123"}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	req.Header.Set("Authorization", "Basic abc123")
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.False(t, *called, "handler should not be called with invalid scheme")
}

func TestAuthHandler_WithToken_WrongToken_Returns401(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "correct-token"}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	req.Header.Set("Authorization", "Bearer wrong-token")
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.False(t, *called, "handler should not be called with wrong token")
}

func TestAuthHandler_WithToken_CorrectToken_PassesThrough(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "correct-token"}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	req.Header.Set("Authorization", "Bearer correct-token")
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called, "handler should be called with correct token")
}

func TestAuthHandler_PublicEndpoints_BypassAuth(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "secret-token"}
	wrapped := s.authHandler(handler)

	// Health endpoint should bypass auth.
	*called = false
	req := httptest.NewRequest("GET", "/v1/health", nil)
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called)

	// Version endpoint should bypass auth.
	*called = false
	req = httptest.NewRequest("GET", "/v1/version", nil)
	w = httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called)

	// Docs endpoint should bypass auth.
	*called = false
	req = httptest.NewRequest("GET", "/v1/docs/openapi.json", nil)
	w = httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called)
}

func TestAuthHandler_TokenWithWhitespace_IsTrimmed(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "token-with-spaces"}
	wrapped := s.authHandler(handler)

	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	req.Header.Set("Authorization", "Bearer  token-with-spaces  ")
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, *called, "handler should be called with whitespace-padded token")
}

func TestAuthHandler_ShortAuthHeader_DoesNotPanic(t *testing.T) {
	t.Parallel()

	handler, called := trackingHandler()
	s := &Server{apiToken: "any-token"}
	wrapped := s.authHandler(handler)

	// Authorization header shorter than "Bearer " prefix.
	req := httptest.NewRequest("GET", "/v1/workspaces/123/config", nil)
	req.Header.Set("Authorization", "Bear")
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.False(t, *called, "handler should not be called with short auth header")
}
