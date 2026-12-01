package stayhttp

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

func api(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		if r.Method == http.MethodPost {
			media, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
			if media != "application/json" {
				fail(w, entity.ErrInput)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host {
					fail(w, entity.ErrAccess)
					return
				}
			}
		}
		next(w, r.WithContext(ctx))
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		fail(w, entity.ErrInput)
		return false
	}
	return true
}

func withToken(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("keys_session")
		if err != nil {
			fail(w, entity.ErrUnauthenticated)
			return
		}
		next(w, r, c.Value)
	}
}

func (s Server) withGuest(
	next func(http.ResponseWriter, *http.Request, session.GuestScope),
) http.HandlerFunc {
	return withToken(func(w http.ResponseWriter, r *http.Request, token string) {
		g, err := s.Accounts.Guest(r.Context(), token)
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r, g)
	})
}

func (s Server) withHotel(
	next func(http.ResponseWriter, *http.Request, session.HotelScope),
) http.HandlerFunc {
	return withToken(func(w http.ResponseWriter, r *http.Request, token string) {
		h, err := s.Accounts.Hotel(r.Context(), token)
		if err != nil {
			fail(w, err)
			return
		}
		next(w, r, h)
	})
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, v)
}

func fail(w http.ResponseWriter, err error) {
	code, msg := http.StatusInternalServerError, "Сбой сервиса"
	switch {
	case errors.Is(err, entity.ErrRequestKeyReuse):
		code, msg = 422, "Ключ подтверждения уже использован для другой брони"
	case errors.Is(err, entity.ErrInput):
		code, msg = 400, "Проверьте введённые данные"
	case errors.Is(err, entity.ErrUnauthenticated):
		code, msg = 401, "Требуется вход"
	case errors.Is(err, entity.ErrAccess):
		code, msg = 403, "Операция недоступна"
	case errors.Is(err, entity.ErrFull):
		code, msg = 409, "Свободных номеров не осталось"
	case errors.Is(err, entity.ErrCapacityConflict):
		code, msg = http.StatusConflict, "Нельзя уменьшить вместимость: в подтверждённой брони больше гостей"
	case errors.Is(err, entity.ErrEmailTaken):
		code, msg = 409, "Почта уже зарегистрирована"
	case errors.Is(err, entity.ErrFields):
		code, msg = 400, "Проверьте даты, категорию и значения полей"
	default:
		log.Printf("request failure type=%T", err)
	}
	reply(w, code, map[string]string{"error": msg})
}
