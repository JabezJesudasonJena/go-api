package products

import (
	"context"
	"log/slog"

	repo "github.com/JabezJesudasonJena/go-api/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	GetSingleProduct(ctx context.Context, id int64) (repo.Product, error)
}
type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	products, err := s.repo.ListProducts(ctx)
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (s *svc) GetSingleProduct(ctx context.Context, productID int64) (repo.Product, error) {
	product, err := s.repo.FindProductByID(ctx, productID)
	if err != nil {
		slog.Error("Failed to find product by id", "errror-product", err)
		return repo.Product{}, err
	}
	return product, nil
}
