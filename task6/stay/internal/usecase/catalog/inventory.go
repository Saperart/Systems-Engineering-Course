package catalog

import (
	"context"
	"strings"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/usecase/session"
)

type HotelRepository interface {
	Inventory(context.Context, int64) ([]entity.Inventory, error)
	Edit(context.Context, int64, entity.Edit) error
	Calendar(context.Context, int64) ([]entity.Booking, error)
}

type HotelService struct {
	hotels HotelRepository
}

func NewHotel(hotels HotelRepository) HotelService {
	return HotelService{hotels: hotels}
}

func (s HotelService) Inventory(ctx context.Context, h session.HotelScope) ([]entity.Inventory, error) {
	if h.ID() == 0 {
		return nil, entity.ErrAccess
	}
	return s.hotels.Inventory(ctx, h.ID())
}

func (s HotelService) Edit(ctx context.Context, h session.HotelScope, i entity.Edit) error {
	if h.ID() == 0 {
		return entity.ErrAccess
	}
	switch i.Kind {
	case "hotel":
		if strings.TrimSpace(i.Name) == "" || i.Zone == "" {
			return entity.ErrInput
		}
	case "category", "room", "rate":
	default:
		return entity.ErrInput
	}
	return s.hotels.Edit(ctx, h.ID(), i)
}

func (s HotelService) Calendar(ctx context.Context, h session.HotelScope) ([]entity.Booking, error) {
	if h.ID() == 0 {
		return nil, entity.ErrAccess
	}
	return s.hotels.Calendar(ctx, h.ID())
}
