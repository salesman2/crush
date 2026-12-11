package server

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// authE2EGet issues a real GET over TCP against the server, optionally with
// an Authorization header, and returns the status code and response body. An
// empty auth value means no header is sent, and a bare token is wrapped in
// "Bearer ". A value that already contains a space is sent verbatim so the
// "wrong scheme" case can be exercised.
func authE2EGet(t *testing.T, base, path, auth string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, nil)
	require.NoError(t, err)
	switch {
	case auth == "":
		// No header.
	case strings.Contains(auth, " "):
		req.Header.Set("Authorization", auth)
	default:
		req.Header.Set("Authorization", "Bearer "+auth)
	}

	// A dedicated transport keeps this probe on its own connection so it
	// never shares state with another probe or with a keep-alive pool.
	transport := &http.Transport{DisableKeepAlives: true}
	t.Cleanup(transport.CloseIdleConnections)

	res, err := (&http.Client{Transport: transport}).Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(body)
}

// TestAuthE2E drives the token-protected server end to end over a real
// loopback TCP connection, exercising the full handler chain (recover,
// logging, auth, cross-origin, router) rather than calling the middleware in
// isolation. It reproduces the manual smoke test:
//
//	/v1/health no token        -> 200
//	/v1/config no token        -> 401
//	/v1/config wrong token     -> 401
//	/v1/config correct token   -> 200
func TestAuthE2E(t *testing.T) {
	// Not parallel: t.Setenv mutates process-wide state that parallel
	// siblings in this package would otherwise observe.
	t.Setenv("CRUSH_API_TOKEN", "test-secret-token")

	srv := NewServer(nil, "tcp", "127.0.0.1:0")
	base, _ := serveOnLoopback(t, srv)
	t.Cleanup(func() { _ = srv.Close() })

	t.Run("health without token is public", func(t *testing.T) {
		code, _ := authE2EGet(t, base, "/v1/health", "")
		require.Equal(t, http.StatusOK, code)
	})

	t.Run("config without token is rejected", func(t *testing.T) {
		code, body := authE2EGet(t, base, "/v1/config", "")
		require.Equal(t, http.StatusUnauthorized, code)
		require.Contains(t, body, "authentication required")
	})

	t.Run("config with wrong token is rejected", func(t *testing.T) {
		code, body := authE2EGet(t, base, "/v1/config", "definitely-wrong")
		require.Equal(t, http.StatusUnauthorized, code)
		require.Contains(t, body, "invalid API token")
	})

	t.Run("config with wrong scheme is rejected", func(t *testing.T) {
		code, body := authE2EGet(t, base, "/v1/config", "Basic test-secret-token")
		require.Equal(t, http.StatusUnauthorized, code)
		require.Contains(t, body, "unsupported authorization scheme")
	})

	t.Run("config with correct token succeeds", func(t *testing.T) {
		code, _ := authE2EGet(t, base, "/v1/config", "test-secret-token")
		require.Equal(t, http.StatusOK, code)
	})
}

// TestAuthE2E_DisabledWithoutToken confirms that when CRUSH_API_TOKEN is
// unset the same real server answers protected endpoints without a token,
// preserving the local Unix-socket deployment behaviour.
func TestAuthE2E_DisabledWithoutToken(t *testing.T) {
	t.Setenv("CRUSH_API_TOKEN", "")

	srv := NewServer(nil, "tcp", "127.0.0.1:0")
	base, _ := serveOnLoopback(t, srv)
	t.Cleanup(func() { _ = srv.Close() })

	code, _ := authE2EGet(t, base, "/v1/config", "")
	require.Equal(t, http.StatusOK, code)
}
