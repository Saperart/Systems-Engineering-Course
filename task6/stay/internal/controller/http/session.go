package stayhttp

import (
	"context"
	"net/http"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

func (s Server) register(w http.ResponseWriter, r *http.Request) {
	openSession(w, r, s.Accounts.Register)
}

func (s Server) login(w http.ResponseWriter, r *http.Request) {
	openSession(w, r, s.Accounts.Login)
}

func openSession(
	w http.ResponseWriter,
	r *http.Request,
	open func(context.Context, entity.Credentials) (entity.Session, error),
) {
	var c entity.Credentials
	if !decode(w, r, &c) {
		return
	}
	result, err := open(r.Context(), c)
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "keys_session",
		Value:    result.Token,
		Path:     "/",
		MaxAge:   43200,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteStrictMode,
	})
	reply(w, 200, result.Principal)
}

func (s Server) logout(w http.ResponseWriter, r *http.Request, token string) {
	err := s.Accounts.Logout(r.Context(), token)
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "keys_session",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	reply(w, 200, true)
}

func (s Server) me(w http.ResponseWriter, r *http.Request, token string) {
	p, err := s.Accounts.Me(r.Context(), token)
	respond(w, p, err)
}
