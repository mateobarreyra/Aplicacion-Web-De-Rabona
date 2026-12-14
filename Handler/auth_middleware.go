package Handler

import (
	"context"
	"net/http"

	"DeRabona/Logic"
)

type contextKey string

const userContextKey contextKey = "usuario_autenticado"

// UsuarioFromContext recupera los claims del usuario autenticado desde el contexto HTTP.
func UsuarioFromContext(ctx context.Context) *Logic.Claims {
	claims, _ := ctx.Value(userContextKey).(*Logic.Claims)
	return claims
}

// RequireAdmin exige una cookie JWT válida con rol "admin" para acceder a la ruta.
func RequireAdmin(auth *Logic.AuthService, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("token")
		if err != nil || c.Value == "" {
			redirigirLogin(w, r)
			return
		}

		claims, err := auth.ValidarToken(c.Value)
		if err != nil {
			redirigirLogin(w, r)
			return
		}

		if claims.Rol != "admin" {
			http.Error(w, "acceso denegado: se requiere rol administrador", http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func redirigirLogin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
