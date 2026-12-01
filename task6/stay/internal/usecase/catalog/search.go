package catalog

import (
	"context"

	"github.com/Saperart/Systems-Engineering-Course/task6/stay/internal/entity"
)

type OfferReader interface {
	Search(context.Context, entity.Search) ([]entity.Offer, error)
}

type SearchService struct {
	offers OfferReader
}

func NewSearch(offers OfferReader) SearchService {
	return SearchService{offers: offers}
}

func (s SearchService) Search(ctx context.Context, q entity.Search) ([]entity.Offer, error) {
	if q.City == "" || q.Party < 1 ||
		!entity.ValidDates(q.Arrival, q.Departure) ||
		(q.Budget != nil && *q.Budget < 0) {
		return nil, entity.ErrInput
	}
	return s.offers.Search(ctx, q)
}
