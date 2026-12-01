package stayhttp

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

//go:embed index.html
var index []byte

type Accounts interface {
	Register(context.Context, entity.Credentials) (entity.Session, error)
	Login(context.Context, entity.Credentials) (entity.Session, error)
	Logout(context.Context, string) error
	Me(context.Context, string) (entity.Principal, error)
	Guest(context.Context, string) (session.GuestScope, error)
	Hotel(context.Context, string) (session.HotelScope, error)
}

type Search interface {
	Search(context.Context, entity.Search) ([]entity.Offer, error)
}

type Bookings interface {
	Confirm(context.Context, session.GuestScope, entity.Intent) (entity.Receipt, error)
	Cancel(context.Context, session.GuestScope, string) error
	History(context.Context, session.GuestScope) ([]entity.Booking, error)
}

type Hotel interface {
	Inventory(context.Context, session.HotelScope) ([]entity.Inventory, error)
	Edit(context.Context, session.HotelScope, entity.Edit) error
	Calendar(context.Context, session.HotelScope) ([]entity.Booking, error)
}

type Server struct {
	Accounts Accounts
	Offers   Search
	Bookings Bookings
	Hotel    Hotel
	Ping     func(context.Context) error
}

func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Ping(r.Context()); err != nil {
			reply(w, 503, "database unavailable")
			return
		}
		reply(w, 200, "ok")
	})
	register := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, api(handler))
	}
	register("GET /api/search", s.search)
	register("POST /api/login", s.login)
	register("POST /api/register", s.register)
	register("POST /api/logout", withToken(s.logout))
	register("GET /api/me", withToken(s.me))
	register("POST /api/book", s.withGuest(s.book))
	register("POST /api/cancel", s.withGuest(s.cancel))
	register("GET /api/history", s.withGuest(s.history))
	register("POST /api/inventory", s.withHotel(s.edit))
	register("GET /api/inventory", s.withHotel(s.inventory))
	register("GET /api/calendar", s.withHotel(s.calendar))
	return mux
}
