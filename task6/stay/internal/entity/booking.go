package entity

import (
	"encoding/json"
	"time"
)

// All offer and confirmation amounts are integer kopecks, including each night's price.
type Night struct {
	Date   string `json:"date"`
	Amount int64  `json:"amount"`
}

type Intent struct {
	RequestKey string `json:"-"`
	Guest      int64  `json:"-"`
	Hotel      int64  `json:"hotel"`
	Category   int16  `json:"category"`
	Party      int16  `json:"party"`
	Arrival    string `json:"arrival"`
	Departure  string `json:"departure"`
	Amount     int64  `json:"amount"`
}

type Receipt struct {
	Code   string  `json:"code,omitempty"`
	Amount int64   `json:"amount"`
	Nights []Night `json:"-"`
}

func ValidDates(arrival, departure string) bool {
	from, err := time.Parse(time.DateOnly, arrival)
	if err != nil {
		return false
	}
	to, err := time.Parse(time.DateOnly, departure)
	return err == nil && to.After(from)
}

type Booking struct {
	Code      string      `json:"code"`
	Hotel     string      `json:"hotel"`
	Category  string      `json:"category"`
	Arrival   string      `json:"arrival"`
	Departure string      `json:"departure"`
	Party     int16       `json:"party"`
	AmountRub json.Number `json:"amount_rub"`
	Status    string      `json:"status"`
	Room      string      `json:"room"`
	Guest     string      `json:"guest"`
}
