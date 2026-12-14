package Handler

import (
	"net/http"
	"strings"
	"time"

	"DeRabona/Logic"
	"DeRabona/Views"
)

type AuthHandler struct {
	Service *Logic.AuthService
}

// LoginPage muestra el formulario de inicio de sesión (GET /login).
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	_ = Views.LoginPage("").Render(r.Context(), w)
}

// LoginSubmit valida credenciales y guarda el JWT en una cookie HttpOnly (POST /login).
func (h *AuthHandler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		_ = Views.LoginPage("Formulario inválido").Render(r.Context(), w)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	tokenString, expirationTime, err := h.Service.Login(r.Context(), username, password)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		_ = Views.LoginPage("Usuario o contraseña incorrectos").Render(r.Context(), w)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    tokenString,
		Path:     "/",
		Expires:  expirationTime,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Logout invalida la cookie del token y redirige a la vista pública (POST /logout).
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
