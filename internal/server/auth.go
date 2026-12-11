package server

import (
	"net/http"
	"strings"
)

// publicPaths are API endpoints that remain unauthenticated so health
// checks and version probes work without a token.
var publicPaths = map[string]bool{
	"GET /v1/health":  true,
	"GET /v1/version": true,
}

// authHandler requires a Bearer token matching s.apiToken on all
// non-public endpoints. When s.apiToken is empty the middleware is a
// no-op, preserving existing behavior for local Unix-socket deployments.
func (s *Server) authHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No token configured: authentication is disabled.
		if s.apiToken == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Public endpoints are always reachable.
		key := r.Method + " " + r.URL.Path
		if publicPaths[key] || strings.HasPrefix(key, "GET /v1/docs/") {
			next.ServeHTTP(w, r)
			return
		}

		// Require Authorization: Bearer <token>.
		auth := r.Header.Get("Authorization")

		if auth == "" {
			s.logError(r, "Missing Authorization header")
			jsonError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(auth, bearerPrefix) {
			s.logError(r, "Unsupported authorization scheme", "scheme", safeAuthorizationScheme(auth))
			jsonError(w, http.StatusUnauthorized, "unsupported authorization scheme")
			return
		}

		token := strings.TrimSpace(auth[len(bearerPrefix):])
		if token != s.apiToken {
			s.logError(r, "Invalid API token")
			jsonError(w, http.StatusUnauthorized, "invalid API token")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// safeAuthorizationScheme returns a sanitized, single-line form of an
// authorization header value for logging. It replaces control characters
// and newlines so they do not break log lines or hide content.
func safeAuthorizationScheme(value string) string {
	if value == "" {
		return ""
	}
	runes := make([]rune, 0, len(value))
	for _, r := range value {
		if r <= 0x1f || r == 0x7f {
			runes = append(runes, '?')
			continue
		}
		runes = append(runes, r)
	}
	return string(runes)
}
