package main

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"app/csrf"
	"app/session"
	"app/templates"
)

func (h *handler) requireSuperUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := session.GetSession(r.Context())
		if s.UserID == 0 {
			needLogin(w, r, r.URL.Path)
			return
		}

		if !s.SuperUser() {
			http.Error(w, "permission denied", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (h *handler) adminView(w http.ResponseWriter, r *http.Request) error {
	return templates.Admin(session.GetSession(r.Context()), csrf.GetToken(r)).Render(r.Context(), w)
}

func (h *handler) adminRevokeSessions(w http.ResponseWriter, r *http.Request) error {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "must be a valid form", http.StatusBadRequest)
		return nil
	}

	if !csrf.Verify(r, r.PostForm.Get(csrf.FormName)) {
		csrf.Clear(w, r)
		http.Error(w, "csrf failed, please go-back and retry", http.StatusBadRequest)
		return nil
	}

	revoked, err := h.RevokeAllSessions(r.Context())
	if err != nil {
		return err
	}

	log.Info().
		Int32("admin_user_id", session.GetSession(r.Context()).UserID).
		Int("revoked", revoked).
		Msg("revoked all sessions")

	http.SetCookie(w, &http.Cookie{
		Name:     session.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
	return nil
}
