package entity

type Credentials struct {
	Email, Password, Name, Role string
}

type Principal struct {
	Role      string `json:"role,omitempty"`
	AccountID int64  `json:"account_id,omitempty"`
	HotelID   int64  `json:"hotel_id,omitempty"`
	Name      string `json:"name,omitempty"`
}

type Session struct {
	Token     string
	Principal Principal
}
