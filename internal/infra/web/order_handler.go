package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/usecase"
)

// createOrderRequest usa json.Number para preservar o texto exato do valor enviado
// (aceita 150.00 ou "150.00"), evitando a conversão para float64 na decodificação.
type createOrderRequest struct {
	CustomerName string      `json:"customer_name"`
	Price        json.Number `json:"price"`
	Tax          json.Number `json:"tax"`
}

// orderResponse expõe os valores monetários como texto decimal com 2 casas ("150.00").
type orderResponse struct {
	ID           string `json:"id"`
	CustomerName string `json:"customer_name"`
	Price        string `json:"price"`
	Tax          string `json:"tax"`
	FinalPrice   string `json:"final_price"`
	CreatedAt    string `json:"created_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// CreateOrderExecutor e a dependencia minima que este adaptador exige do caso de uso de criacao.
type CreateOrderExecutor interface {
	Execute(ctx context.Context, input usecase.CreateOrderInputDTO) (usecase.OrderOutputDTO, error)
}

// ListOrdersExecutor e a dependencia minima que este adaptador exige do caso de uso de listagem.
type ListOrdersExecutor interface {
	Execute(ctx context.Context) ([]usecase.OrderOutputDTO, error)
}

// OrderHandler é o adaptador REST que traduz HTTP <-> Casos de Uso.
type OrderHandler struct {
	createOrderUC CreateOrderExecutor
	listOrdersUC  ListOrdersExecutor
}

// NewOrderHandler instancia o handler REST.
func NewOrderHandler(createUC CreateOrderExecutor, listUC ListOrdersExecutor) *OrderHandler {
	return &OrderHandler{
		createOrderUC: createUC,
		listOrdersUC:  listUC,
	}
}

// RegisterRoutes registra os endpoints REST usando o roteador nativo do Go 1.22+.
func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /order", h.Create)
	mux.HandleFunc("GET /order", h.List)
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON payload"})
		return
	}

	out, err := h.createOrderUC.Execute(r.Context(), usecase.CreateOrderInputDTO{
		CustomerName: req.CustomerName,
		Price:        req.Price.String(),
		Tax:          req.Tax.String(),
	})
	if err != nil {
		if isValidationError(err) {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		log.Printf("REST POST /order error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to create order"})
		return
	}

	writeJSON(w, http.StatusCreated, toOrderResponse(out))
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	orders, err := h.listOrdersUC.Execute(r.Context())
	if err != nil {
		log.Printf("REST GET /order error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "failed to list orders"})
		return
	}

	resp := make([]orderResponse, 0, len(orders))
	for _, o := range orders {
		resp = append(resp, toOrderResponse(o))
	}

	writeJSON(w, http.StatusOK, resp)
}

func toOrderResponse(o usecase.OrderOutputDTO) orderResponse {
	return orderResponse{
		ID:           o.ID,
		CustomerName: o.CustomerName,
		Price:        o.Price,
		Tax:          o.Tax,
		FinalPrice:   o.FinalPrice,
		CreatedAt:    o.CreatedAt,
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, entity.ErrEmptyID) ||
		errors.Is(err, entity.ErrEmptyCustomerName) ||
		errors.Is(err, entity.ErrInvalidPrice) ||
		errors.Is(err, entity.ErrInvalidTax) ||
		errors.Is(err, entity.ErrInvalidAmount) ||
		errors.Is(err, entity.ErrAmountTooLarge)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
