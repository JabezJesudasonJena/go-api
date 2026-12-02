-- name: ListProducts :many
SELECT
*
FROM
    products;

-- name: FindProductByID :one
SELECT
    *
FROM
    products
WHERE
    id = $1;

-- name: CreateOrder :one
INSERT INTO orders (cust_id)
VALUES ($1)
RETURNING *;

-- name: CreateOrderitems :many
INSERT INTO order_items (order_id, product_id, quantity, price_cents)
VALUES ($1, $2, $3, $4)
RETURNING *;