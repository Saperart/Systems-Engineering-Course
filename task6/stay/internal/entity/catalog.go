package entity

import "encoding/json"

type Search struct {
	City, Arrival, Departure string
	Party                    int16
	Flexible                 bool
	Budget                   *int64
	Amenities                []string
}

type Offer struct {
	Hotel     int64   `json:"hotel"`
	Name      string  `json:"name"`
	Category  int16   `json:"category"`
	Label     string  `json:"label"`
	Arrival   string  `json:"arrival"`
	Departure string  `json:"departure"`
	Amount    int64   `json:"amount"`
	Nights    []Night `json:"nights,omitempty"`
}

type Edit struct {
	Kind, Name, City, Address, Zone, Room, Night string
	Amenities                                    []string
	Category, Capacity                           int16
	Amount                                       int64
	Published                                    bool
}

type Inventory struct {
	Name       string     `json:"name"`
	City       string     `json:"city"`
	Address    string     `json:"address"`
	Zone       string     `json:"time_zone"`
	Published  bool       `json:"is_published"`
	Amenities  []string   `json:"amenities"`
	Categories []Category `json:"categories"`
	Rooms      []Room     `json:"rooms"`
	Rates      []Rate     `json:"rates"`
}

type Category struct {
	Hotel    int64  `json:"hotel_id"`
	Number   int16  `json:"category_no"`
	Name     string `json:"name"`
	Capacity int16  `json:"capacity"`
}

type Room struct {
	ID       int64  `json:"room_id"`
	Hotel    int64  `json:"hotel_id"`
	Category int16  `json:"category_no"`
	Number   string `json:"room_no"`
}

type Rate struct {
	Hotel    int64       `json:"hotel_id"`
	Category int16       `json:"category_no"`
	Night    string      `json:"night"`
	PriceRub json.Number `json:"price_rub"`
}
