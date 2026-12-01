// Package entity defines identity data independently of transport and storage.
package entity

import "errors"

type Role string

const (
	Guest          Role = "guest"
	Representative Role = "rep"
)

type Credentials struct {
	Email, Password, Name string
	Role                  Role
}

type Principal struct {
	Role               Role
	AccountID, HotelID int64
	Name               string
}

type Session struct {
	Token     string
	Principal Principal
}

type NewGuest struct {
	Email, Name, PasswordHash string
}

type Account struct {
	Principal    Principal
	PasswordHash string
}

// TokenDigest is the SHA-256 digest of the hex-encoded bearer token.
// A repository never receives the bearer token itself.
type TokenDigest [32]byte

var (
	ErrInvalidArgument = errors.New("invalid identity input")
	ErrUnauthenticated = errors.New("invalid credentials or session")
	ErrAlreadyExists   = errors.New("guest already exists")
	ErrUnavailable     = errors.New("identity store unavailable")
	ErrInternal        = errors.New("identity operation failed")
)
