package grpc

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
)

func rpcError(err error) error {
	code := codes.Internal
	switch {
	case errors.Is(err, entity.ErrInvalidArgument):
		code = codes.InvalidArgument
	case errors.Is(err, entity.ErrAlreadyExists):
		code = codes.AlreadyExists
	case errors.Is(err, entity.ErrUnauthenticated):
		code = codes.Unauthenticated
	case errors.Is(err, entity.ErrUnavailable):
		code = codes.Unavailable
	}
	return status.Error(code, code.String())
}
