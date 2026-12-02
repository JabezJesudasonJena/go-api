package products

import (
	"log/slog"
	"net/http"

	"github.com/JabezJesudasonJena/go-api/internal/json"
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
	if err := h.service.ListProducts(r.Context()); err != nil {
		slog.Error("Error listing products: ", "error", err)
		// Error middleware for the Client {w writer / requestWriterr, error declatation, statusCode}
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	products := struct {
		Products []string `json:"products"`
	}{}

	json.Write(w, http.StatusOK, products)
}
