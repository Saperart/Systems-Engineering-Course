package stayhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

func TestNoCookieCannotReadHistory(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/history", nil)
	w := httptest.NewRecorder()
	(Server{}).Handler().ServeHTTP(w, r)
	require.Equal(t, 401, w.Code)
	require.JSONEq(t, `{"error":"Требуется вход"}`, w.Body.String())
}

type identitySpy struct {
	session.Identity
	role  string
	calls int
}

func (i *identitySpy) Resolve(context.Context, string) (entity.Principal, error) {
	i.calls++
	return entity.Principal{
		Role:      i.role,
		AccountID: 7,
	}, nil
}

type bookingSpy struct {
	Bookings
	calls  int
	nights []entity.Night
}

func (b *bookingSpy) Confirm(
	ctx context.Context,
	g session.GuestScope,
	i entity.Intent,
) (entity.Receipt, error) {
	b.calls++
	return entity.Receipt{
		Amount: 1040000,
		Nights: b.nights,
	}, entity.ErrPrice
}

func bookRequest(s Server, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/api/book", strings.NewReader(body))
	r.AddCookie(&http.Cookie{
		Name:  "keys_session",
		Value: "valid",
	})
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestPriceConflictDoesNotReturnBookingCode(t *testing.T) {
	identity := &identitySpy{role: "guest"}
	b := &bookingSpy{
		nights: []entity.Night{
			{Date: "2030-07-04", Amount: 480000},
			{Date: "2030-07-05", Amount: 560000},
		},
	}
	w := bookRequest(Server{
		Accounts: session.New(identity),
		Bookings: b,
	}, `{"amount":1000000}`)
	require.Equal(t, 409, w.Code)
	require.JSONEq(
		t,
		`{"error":"Цена изменилась. Подтвердите новую сумму","new_amount":1040000,"nights":[{"date":"2030-07-04","amount":480000},{"date":"2030-07-05","amount":560000}]}`,
		w.Body.String(),
	)
	require.Equal(t, 1, identity.calls)
	require.Equal(t, 1, b.calls)
}

func TestWrongRoleDeniedBeforeInvalidBookingBody(t *testing.T) {
	identity := &identitySpy{role: "rep"}
	b := new(bookingSpy)
	w := bookRequest(Server{
		Accounts: session.New(identity),
		Bookings: b,
	}, `{`)
	require.Equal(t, 403, w.Code)
	require.Equal(t, 1, identity.calls)
	require.Zero(t, b.calls)
}

func TestPriceConflictWithoutBreakdownKeepsOriginalJSON(t *testing.T) {
	auth := &identitySpy{role: "guest"}
	w := bookRequest(Server{
		Accounts: session.New(auth),
		Bookings: &bookingSpy{},
	}, `{"amount":1000000}`)
	require.Equal(t, 409, w.Code)
	require.JSONEq(
		t,
		`{"error":"Цена изменилась. Подтвердите новую сумму","new_amount":1040000}`,
		w.Body.String(),
	)
}
