// Package wiring_test verifica que REST, gRPC e GraphQL chegam ao mesmo ListOrdersUseCase.
// Os três adaptadores reais são ligados a UMA instância do caso de uso, como no main.go,
// com um repositório em memória que conta as leituras. Não há servidor externo nem banco:
// REST e GraphQL usam httptest e o gRPC usa bufconn (conexão em memória).
package wiring_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/truecloud-challenge/orders/internal/entity"
	"github.com/truecloud-challenge/orders/internal/infra/graphql/graph"
	grpcservice "github.com/truecloud-challenge/orders/internal/infra/grpc"
	"github.com/truecloud-challenge/orders/internal/infra/grpc/pb"
	"github.com/truecloud-challenge/orders/internal/infra/web"
	"github.com/truecloud-challenge/orders/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// countingRepo implementa usecase.OrderLister e usecase.OrderCreator e conta as leituras.
type countingRepo struct {
	reads  atomic.Int32
	orders []entity.Order
	err    error
}

func (r *countingRepo) FindAll(context.Context) ([]entity.Order, error) {
	r.reads.Add(1)
	return r.orders, r.err
}

func (r *countingRepo) Save(context.Context, entity.Order) error { return nil }

// order é a forma comum usada para comparar as respostas dos três protocolos.
type order struct{ ID, CustomerName, Price, Tax, FinalPrice, CreatedAt string }

type adapters struct {
	restURL    string
	graphqlURL string
	grpc       pb.OrderServiceClient
}

// wire monta os três adaptadores sobre uma única instância de ListOrdersUseCase.
func wire(t *testing.T, repo *countingRepo) adapters {
	t.Helper()
	listUC := usecase.NewListOrdersUseCase(repo)

	mux := http.NewServeMux()
	web.NewOrderHandler(usecase.NewCreateOrderUseCase(repo), listUC).RegisterRoutes(mux)
	restSrv := httptest.NewServer(mux)
	t.Cleanup(restSrv.Close)

	gqlSrv := httptest.NewServer(handler.NewDefaultServer(
		graph.NewExecutableSchema(graph.Config{Resolvers: graph.NewResolver(listUC)}),
	))
	t.Cleanup(gqlSrv.Close)

	lis := bufconn.Listen(1 << 20)
	grpcSrv := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcSrv, grpcservice.NewOrderService(listUC))
	go func() { _ = grpcSrv.Serve(lis) }()
	t.Cleanup(grpcSrv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return adapters{restURL: restSrv.URL, graphqlURL: gqlSrv.URL, grpc: pb.NewOrderServiceClient(conn)}
}

func listREST(t *testing.T, a adapters) (int, []order) {
	t.Helper()
	resp, err := http.Get(a.restURL + "/order")
	if err != nil {
		t.Fatalf("REST request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}

	var body []map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("REST decode: %v", err)
	}
	out := make([]order, 0, len(body))
	for _, m := range body {
		out = append(out, order{m["id"], m["customer_name"], m["price"], m["tax"], m["final_price"], m["created_at"]})
	}
	return resp.StatusCode, out
}

func listGraphQL(t *testing.T, a adapters) ([]order, []any) {
	t.Helper()
	query := `{"operationName":"ListOrders","query":"query ListOrders { listOrders { id customerName price tax finalPrice createdAt } }"}`
	resp, err := http.Post(a.graphqlURL, "application/json", bytes.NewBufferString(query))
	if err != nil {
		t.Fatalf("GraphQL request: %v", err)
	}
	defer resp.Body.Close()

	var body struct {
		Data *struct {
			ListOrders []map[string]string `json:"listOrders"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("GraphQL decode: %v", err)
	}
	if body.Data == nil {
		return nil, body.Errors
	}
	out := make([]order, 0, len(body.Data.ListOrders))
	for _, m := range body.Data.ListOrders {
		out = append(out, order{m["id"], m["customerName"], m["price"], m["tax"], m["finalPrice"], m["createdAt"]})
	}
	return out, body.Errors
}

func listGRPC(a adapters) ([]order, error) {
	resp, err := a.grpc.ListOrders(context.Background(), &pb.Blank{})
	if err != nil {
		return nil, err
	}
	out := make([]order, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		out = append(out, order{o.Id, o.CustomerName, o.Price, o.Tax, o.FinalPrice, o.CreatedAt})
	}
	return out, nil
}

// A ordem dos resultados é livre, então a comparação ordena por ID.
func byID(o []order) []order {
	sort.Slice(o, func(i, j int) bool { return o[i].ID < o[j].ID })
	return o
}

func TestAllAdaptersShareTheSameListOrdersUseCase(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	o1, _ := entity.NewOrder("id-a", "Ana Souza", 15000, 1500, now)
	o2, _ := entity.NewOrder("id-b", "Bruno Lima", 29990, 2010, now)
	repo := &countingRepo{orders: []entity.Order{o1, o2}}
	a := wire(t, repo)

	httpStatus, rest := listREST(t, a)
	gql, gqlErrs := listGraphQL(t, a)
	grpcOrders, grpcErr := listGRPC(a)
	if httpStatus != http.StatusOK || gqlErrs != nil || grpcErr != nil {
		t.Fatalf("unexpected failure: rest=%d graphql=%v grpc=%v", httpStatus, gqlErrs, grpcErr)
	}

	// Uma chamada por protocolo = três leituras no mesmo repositório, via o mesmo caso de uso.
	if n := repo.reads.Load(); n != 3 {
		t.Fatalf("expected 3 repository reads (one per adapter), got %d", n)
	}

	rest, gql, grpcOrders = byID(rest), byID(gql), byID(grpcOrders)
	if len(rest) != 2 || len(gql) != 2 || len(grpcOrders) != 2 {
		t.Fatalf("expected 2 orders in each protocol, got rest=%d graphql=%d grpc=%d", len(rest), len(gql), len(grpcOrders))
	}
	for i := range rest {
		if rest[i] != gql[i] || rest[i] != grpcOrders[i] {
			t.Fatalf("protocols diverge at %d:\nREST    = %+v\nGraphQL = %+v\ngRPC    = %+v", i, rest[i], gql[i], grpcOrders[i])
		}
	}
	if rest[1].Price != "299.90" || rest[1].FinalPrice != "320.00" {
		t.Fatalf("unexpected monetary values: %+v", rest[1])
	}
}

func TestAllAdaptersReturnEmptyListForEmptyRepository(t *testing.T) {
	a := wire(t, &countingRepo{})

	httpStatus, rest := listREST(t, a)
	gql, gqlErrs := listGraphQL(t, a)
	grpcOrders, grpcErr := listGRPC(a)

	if httpStatus != http.StatusOK || gqlErrs != nil || grpcErr != nil {
		t.Fatalf("empty repository must not fail: rest=%d graphql=%v grpc=%v", httpStatus, gqlErrs, grpcErr)
	}
	if len(rest) != 0 || len(gql) != 0 || len(grpcOrders) != 0 {
		t.Fatalf("expected empty lists, got rest=%v graphql=%v grpc=%v", rest, gql, grpcOrders)
	}
}

func TestReadErrorReachesEveryAdapter(t *testing.T) {
	a := wire(t, &countingRepo{err: errors.New("connection refused")})

	httpStatus, _ := listREST(t, a)
	_, gqlErrs := listGraphQL(t, a)
	_, grpcErr := listGRPC(a)

	if httpStatus != http.StatusInternalServerError {
		t.Fatalf("REST: expected 500, got %d", httpStatus)
	}
	if len(gqlErrs) == 0 {
		t.Fatal("GraphQL: expected an error, not an empty list")
	}
	if code := status.Code(grpcErr); code != codes.Internal {
		t.Fatalf("gRPC: expected codes.Internal, got %v", code)
	}
}
