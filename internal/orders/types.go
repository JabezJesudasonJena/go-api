package orders

import (
	"context"

	repo "github.com/JabezJesudasonJena/go-api/internal/adapters/postgresql/sqlc"
)

type orderItem struct {
	ProductId int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type createOrderParams struct {
	CustomerId int64       `json:"customer_id"`
	Items      []orderItem `json:"items"`
}

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error)
}
