package orders

import (
	"errors"
	"log"
	"net/http"

	"github.com/JabezJesudasonJena/go-api/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var tempOrder createOrderParams
	// Validation of the data req.body from the client
	if err := json.Read(r, &tempOrder); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// PlaceOrder handles the server logic
	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if errors.Is(err, ErrProductNoStock) {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, createdOrder)
}
