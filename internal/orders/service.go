package orders

import (
	"context"
	"errors"
	"fmt"

	repo "github.com/JabezJesudasonJena/go-api/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
	}
}

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNoStock  = errors.New("product does not have a stock")
)

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error) {
	// validate payload
	if tempOrder.CustomerId == 0 {
		return repo.Order{}, fmt.Errorf("customer id is required")
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("items is required")
	}
	// begin a transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	// Rollback the transaction
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	//create an order creates a transaction adn tests it for errors
	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerId)
	if err != nil {
		return repo.Order{}, err
	}

	// look for the product if exists
	for _, i := range tempOrder.Items {
		product, err := qtx.FindProductByID(ctx, i.ProductId)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}


		if int64(product.Quantity) < i.Quantity {
			return repo.Order{}, ErrProductNoStock
		}
		// create order item
		_, err = qtx.CreateOrderitems(ctx, repo.CreateOrderitemsParams{
			OrderID:    order.ID,
			ProductID:  i.ProductId,
			PriceCents: product.PriceInCents,
		})

		if err != nil {
			return repo.Order{}, err
		}
		// TODO
		// Challenge: Update the product stock quantity
	}
	tx.Commit(ctx)

	return order, nil
}
