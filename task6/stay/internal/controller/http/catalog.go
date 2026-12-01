package stayhttp

import (
	"net/http"
	"strconv"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

func (s Server) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	party, err := strconv.ParseInt(q.Get("party"), 10, 16)
	if err != nil {
		fail(w, entity.ErrInput)
		return
	}
	input := entity.Search{
		City:      q.Get("city"),
		Arrival:   q.Get("arrival"),
		Departure: q.Get("departure"),
		Party:     int16(party),
		Flexible:  q.Get("flex") == "1",
		Amenities: q["amenity"],
	}
	if raw := q.Get("budget"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fail(w, entity.ErrInput)
			return
		}
		input.Budget = &v
	}
	offers, err := s.Offers.Search(r.Context(), input)
	respond(w, offers, err)
}

func (s Server) edit(w http.ResponseWriter, r *http.Request, h session.HotelScope) {
	var i entity.Edit
	if !decode(w, r, &i) {
		return
	}
	respond(w, true, s.Hotel.Edit(r.Context(), h, i))
}

func (s Server) inventory(w http.ResponseWriter, r *http.Request, h session.HotelScope) {
	v, err := s.Hotel.Inventory(r.Context(), h)
	respond(w, v, err)
}

func (s Server) calendar(w http.ResponseWriter, r *http.Request, h session.HotelScope) {
	v, err := s.Hotel.Calendar(r.Context(), h)
	respond(w, v, err)
}
