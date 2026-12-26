package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	authapp "kkib/backend/internal/application/auth"
	"kkib/backend/internal/domain/auth"
	"kkib/backend/internal/domain/shared"
)

const sessionCookieName = "__Host-sid"

type contextKey string

const authenticatedContextKey contextKey = "authenticated"

func (s *Server) requireOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		requiresOrigin := r.Method != http.MethodGet && r.Method != http.MethodHead
		if requiresOrigin && origin != s.config.PublicOrigin {
			writeError(w, http.StatusForbidden, "forbidden", "許可されていないリクエストです", nil)
			return
		}
		if !requiresOrigin && origin != "" && origin != s.config.PublicOrigin {
			writeError(w, http.StatusForbidden, "forbidden", "許可されていないリクエストです", nil)
			return
		}
		next(w, r)
	}
}

func (s *Server) authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.auth == nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "認証が必要です", nil)
			return
		}
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "認証が必要です", nil)
			return
		}
		proofToken := r.Header.Get("DPoP")
		expectedURL := s.config.PublicOrigin + r.URL.EscapedPath()
		authenticated, err := s.auth.Authenticate(r.Context(), cookie.Value, proofToken, r.Method, expectedURL)
		if err != nil {
			if errors.Is(err, shared.ErrUnauthenticated) {
				clearSessionCookie(w)
				writeError(w, http.StatusUnauthorized, "unauthenticated", "認証が必要です", nil)
				return
			}
			s.writeServiceError(w, err)
			return
		}
		ctx := context.WithValue(r.Context(), authenticatedContextKey, authenticated)
		next(w, r.WithContext(ctx))
	}
}

func authenticatedFromContext(ctx context.Context) authapp.Authenticated {
	value, _ := ctx.Value(authenticatedContextKey).(authapp.Authenticated)
	return value
}

func requireStepUp(authenticated authapp.Authenticated) error {
	if !authenticated.Session.ElevatedAt(time.Now().UTC()) {
		return shared.ErrStepUpRequired
	}
	return nil
}

func (s *Server) requireElevated(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authenticated := authenticatedFromContext(r.Context())
		if !authenticated.Session.ElevatedAt(time.Now().UTC()) {
			writeError(w, http.StatusForbidden, "step_up_required", "再認証が必要です", nil)
			return
		}
		next(w, r)
	}
}

func sessionCookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   int(auth.SessionAbsoluteTTL.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func normalizeOrigin(value string) string {
	return strings.TrimRight(value, "/")
}
