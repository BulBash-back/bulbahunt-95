package middleware

import (
	"context"
	"net/http"

	"recruitment-agency/internal/model"
)

type contextKey string

const SessionKey contextKey = "session"

// GetSession извлекает данные сессии из контекста запроса.
func GetSession(r *http.Request) *model.SessionData {
	if s, ok := r.Context().Value(SessionKey).(*model.SessionData); ok {
		return s
	}
	return nil
}

// LoadSession загружает данные сессии в контекст для каждого запроса (если кука валидна),
// не блокируя неавторизованные запросы.
func LoadSession(sessionStore SessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_token")
			if err != nil || cookie.Value == "" {
				next.ServeHTTP(w, r)
				return
			}

			session, err := sessionStore.Get(r.Context(), cookie.Value)
			if err != nil || session == nil {
				// Просроченная или невалидная кука — удаляем
				http.SetCookie(w, &http.Cookie{
					Name:     "session_token",
					Value:    "",
					Path:     "/",
					MaxAge:   -1,
					HttpOnly: true,
				})
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), SessionKey, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAuth блокирует неавторизованных пользователей и редиректит на /login.
func RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session := GetSession(r)
			if session == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole проверяет, что у пользователя есть одна из указанных ролей.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session := GetSession(r)
			if session == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			for _, role := range roles {
				if session.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Если роль не совпадает — перенаправляем на соответствующий дашборд текущей роли
			var redirectURL string
			switch session.Role {
			case model.RoleAdmin:
				redirectURL = "/admin"
			case model.RoleRecruiter:
				redirectURL = "/recruiter/dashboard"
			case model.RoleEmployer:
				redirectURL = "/employer/dashboard"
			case model.RoleCandidate:
				redirectURL = "/candidate/dashboard"
			default:
				redirectURL = "/login"
			}

			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", redirectURL)
				w.WriteHeader(http.StatusOK)
				return
			}
			http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		})
	}
}

type SessionStore interface {
	Get(ctx context.Context, token string) (*model.SessionData, error)
	Create(ctx context.Context, data *model.SessionData) (string, error)
	Delete(ctx context.Context, token string) error
}
