package products

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/JabezJesudasonJena/go-api/internal/json"
	"github.com/go-chi/chi/v5"
)

type handler struct {
	service Service
}

func Newhandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	//	1. Call the service -> ListProduct
	//	2. Return JSON in an HTTP response
	products, err := h.service.ListProducts(r.Context())

	if err != nil {
		slog.Error("Error listing products: ", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)
}

func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request) {
	productId := chi.URLParam(r, "id")

	if productId == "" {
		slog.Error("Failed to find product by id", "errror-product-id", nil)
	}

	s, err := strconv.ParseInt(productId, 10, 64)
	if err != nil {
		slog.Error("Failed to find product by id", "errror-product-id", productId)
	}
	product, err := h.service.GetSingleProduct(r.Context(), s)
	if err != nil {
		slog.Error("Error finding product by id", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}
