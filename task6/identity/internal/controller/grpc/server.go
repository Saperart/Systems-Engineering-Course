// Package grpc exposes identity use cases using the generated RPC contract.
package grpc

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/identity/internal/entity"
	rpc "github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
)

type UseCase interface {
	Register(context.Context, entity.Credentials) (entity.Session, error)
	Login(context.Context, entity.Credentials) (entity.Session, error)
	Resolve(context.Context, string) (entity.Principal, error)
	Logout(context.Context, string) error
}

type Server struct {
	rpc.UnimplementedIdentityServer
	identity UseCase
}

func New(identity UseCase) *Server {
	return &Server{identity: identity}
}

func (s *Server) Register(ctx context.Context, in *rpc.Credentials) (*rpc.Session, error) {
	session, err := s.identity.Register(ctx, credentials(in))
	return sessionReply(session, err)
}

func (s *Server) Login(ctx context.Context, in *rpc.Credentials) (*rpc.Session, error) {
	session, err := s.identity.Login(ctx, credentials(in))
	return sessionReply(session, err)
}

func (s *Server) Resolve(ctx context.Context, in *rpc.Token) (*rpc.Principal, error) {
	p, err := s.identity.Resolve(ctx, in.GetToken())
	if err != nil {
		return nil, rpcError(err)
	}
	return principal(p), nil
}

func (s *Server) Logout(ctx context.Context, in *rpc.Token) (*rpc.Empty, error) {
	if err := s.identity.Logout(ctx, in.GetToken()); err != nil {
		return nil, rpcError(err)
	}
	return &rpc.Empty{}, nil
}

func credentials(in *rpc.Credentials) entity.Credentials {
	return entity.Credentials{
		Email:    in.GetEmail(),
		Password: in.GetPassword(),
		Name:     in.GetName(),
		Role:     entity.Role(in.GetRole()),
	}
}

func principal(p entity.Principal) *rpc.Principal {
	return &rpc.Principal{
		Role:      string(p.Role),
		AccountId: p.AccountID,
		HotelId:   p.HotelID,
		Name:      p.Name,
	}
}

func sessionReply(s entity.Session, err error) (*rpc.Session, error) {
	if err != nil {
		return nil, rpcError(err)
	}
	return &rpc.Session{
		Token:     s.Token,
		Principal: principal(s.Principal),
	}, nil
}
