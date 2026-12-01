package stayhttp

import (
	"errors"
	"net/http"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

func (s Server) book(w http.ResponseWriter, r *http.Request, g session.GuestScope) {
	var i entity.Intent
	if !decode(w, r, &i) {
		return
	}
	i.RequestKey = r.Header.Get("Idempotency-Key")
	receipt, err := s.Bookings.Confirm(r.Context(), g, i)
	if errors.Is(err, entity.ErrPrice) {
		reply(w, http.StatusConflict, struct {
			Error     string         `json:"error"`
			NewAmount int64          `json:"new_amount"`
			Nights    []entity.Night `json:"nights,omitempty"`
		}{
			"Цена изменилась. Подтвердите новую сумму",
			receipt.Amount,
			receipt.Nights,
		})
		return
	}
	respond(w, receipt, err)
}

func (s Server) cancel(w http.ResponseWriter, r *http.Request, g session.GuestScope) {
	var i struct{ Code string }
	if !decode(w, r, &i) {
		return
	}
	respond(w, true, s.Bookings.Cancel(r.Context(), g, i.Code))
}

func (s Server) history(w http.ResponseWriter, r *http.Request, g session.GuestScope) {
	rows, err := s.Bookings.History(r.Context(), g)
	respond(w, rows, err)
}
