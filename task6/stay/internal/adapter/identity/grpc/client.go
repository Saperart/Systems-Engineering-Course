package identitygrpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Saperart/Systems-Engineering-Course/task6/pkg/generated/identity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type Client struct {
	rpc rpc.IdentityClient
}

func New(client rpc.IdentityClient) *Client {
	return &Client{rpc: client}
}

func domainError(err error) error {
	switch status.Code(err) {
	case codes.InvalidArgument:
		return entity.ErrInput
	case codes.AlreadyExists:
		return entity.ErrEmailTaken
	case codes.Unauthenticated:
		return entity.ErrUnauthenticated
	}
	return err
}

func credentials(c entity.Credentials) *rpc.Credentials {
	return &rpc.Credentials{
		Email:    c.Email,
		Password: c.Password,
		Name:     c.Name,
		Role:     c.Role,
	}
}

func principal(p *rpc.Principal) entity.Principal {
	return entity.Principal{
		Role:      p.GetRole(),
		AccountID: p.GetAccountId(),
		HotelID:   p.GetHotelId(),
		Name:      p.GetName(),
	}
}

func session(reply *rpc.Session, err error) (entity.Session, error) {
	if err != nil {
		return entity.Session{}, domainError(err)
	}
	return entity.Session{
		Token:     reply.GetToken(),
		Principal: principal(reply.GetPrincipal()),
	}, nil
}

func (c *Client) Register(ctx context.Context, creds entity.Credentials) (entity.Session, error) {
	return session(c.rpc.Register(ctx, credentials(creds)))
}

func (c *Client) Login(ctx context.Context, creds entity.Credentials) (entity.Session, error) {
	return session(c.rpc.Login(ctx, credentials(creds)))
}

func (c *Client) Resolve(ctx context.Context, token string) (entity.Principal, error) {
	p, err := c.rpc.Resolve(ctx, &rpc.Token{Token: token})
	if err != nil {
		return entity.Principal{}, domainError(err)
	}
	return principal(p), nil
}

func (c *Client) Logout(ctx context.Context, token string) error {
	_, err := c.rpc.Logout(ctx, &rpc.Token{Token: token})
	return domainError(err)
}
