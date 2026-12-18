package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/infra/web"
	"github.com/truecloud-challenge/orders/internal/usecase"
)

type memoryOrderRepo struct {
	orders  []entity.Order
	listErr error
}

func (m *memoryOrderRepo) Save(_ context.Context, order entity.Order) error {
	m.orders = append(m.orders, order)
	return nil
}

func (m *memoryOrderRepo) FindAll(_ context.Context) ([]entity.Order, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.orders, nil
}

func TestOrderHandler_CreateAndList(t *testing.T) {
	repo := &memoryOrderRepo{}
	handler := web.NewOrderHandler(
		usecase.NewCreateOrderUseCase(repo),
		usecase.NewListOrdersUseCase(repo),
	)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// 1. Banco vazio deve retornar HTTP 200 e JSON "[]"
	reqEmpty := httptest.NewRequest(http.MethodGet, "/order", nil)
	recEmpty := httptest.NewRecorder()
	mux.ServeHTTP(recEmpty, reqEmpty)

	if recEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recEmpty.Code)
	}
	if strings.TrimSpace(recEmpty.Body.String()) != "[]" {
		t.Fatalf("expected [], got %s", recEmpty.Body.String())
	}

	// 2. Criar pedido via POST /order deve retornar HTTP 201 com ID gerado
	body := bytes.NewBufferString(`{"customer_name":"Carlos","price":100.0,"tax":10.5}`)
	reqCreate := httptest.NewRequest(http.MethodPost, "/order", body)
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)

	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(recCreate.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if created["id"] == "" || created["final_price"] != "110.50" {
		t.Fatalf("unexpected created order payload: %+v", created)
	}

	// 3. Erro de leitura deve propagar HTTP 500
	repo.listErr = errors.New("db down")
	reqErr := httptest.NewRequest(http.MethodGet, "/order", nil)
	recErr := httptest.NewRecorder()
	mux.ServeHTTP(recErr, reqErr)

	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on db error, got %d", recErr.Code)
	}
}

func TestOrderHandler_CreateMoneyFormats(t *testing.T) {
	repo := &memoryOrderRepo{}
	mux := http.NewServeMux()
	web.NewOrderHandler(usecase.NewCreateOrderUseCase(repo), usecase.NewListOrdersUseCase(repo)).RegisterRoutes(mux)

	post := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/order", bytes.NewBufferString(body)))
		return rec
	}

	tests := []struct {
		name           string
		body           string
		wantStatus     int
		wantPrice      string
		wantFinalPrice string
	}{
		{"numero JSON", `{"customer_name":"Ana","price":299.90,"tax":20.10}`, http.StatusCreated, "299.90", "320.00"},
		{"string decimal", `{"customer_name":"Ana","price":"299.9","tax":"20.1"}`, http.StatusCreated, "299.90", "320.00"},
		{"inteiro", `{"customer_name":"Ana","price":150,"tax":0}`, http.StatusCreated, "150.00", "150.00"},
		{"mais de 2 casas e rejeitado", `{"customer_name":"Ana","price":1.005,"tax":0}`, http.StatusBadRequest, "", ""},
		{"notacao cientifica e rejeitada", `{"customer_name":"Ana","price":1e2,"tax":0}`, http.StatusBadRequest, "", ""},
		{"price ausente e rejeitado", `{"customer_name":"Ana","tax":1}`, http.StatusBadRequest, "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := post(tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if tc.wantStatus != http.StatusCreated {
				return
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if got["price"] != tc.wantPrice || got["final_price"] != tc.wantFinalPrice {
				t.Fatalf("expected price=%s final_price=%s, got %+v", tc.wantPrice, tc.wantFinalPrice, got)
			}
		})
	}
}
