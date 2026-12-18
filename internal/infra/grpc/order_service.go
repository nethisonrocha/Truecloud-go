package grpcservice

import (
	"context"
	"log"

	"github.com/truecloud-challenge/orders/internal/infra/grpc/pb"
	"github.com/truecloud-challenge/orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListOrdersExecutor e a dependencia minima que este adaptador exige do caso de uso de listagem.
type ListOrdersExecutor interface {
	Execute(ctx context.Context) ([]usecase.OrderOutputDTO, error)
}

// OrderService é o adaptador gRPC que delega a listagem ao ListOrdersUseCase.
type OrderService struct {
	pb.UnimplementedOrderServiceServer
	listOrdersUC ListOrdersExecutor
}

// NewOrderService instancia o serviço gRPC.
func NewOrderService(listUC ListOrdersExecutor) *OrderService {
	return &OrderService{
		listOrdersUC: listUC,
	}
}

// ListOrders consulta os pedidos pelo caso de uso único e converte para Protobuf.
func (s *OrderService) ListOrders(ctx context.Context, _ *pb.Blank) (*pb.ListOrdersResponse, error) {
	orders, err := s.listOrdersUC.Execute(ctx)
	if err != nil {
		log.Printf("gRPC ListOrders error: %v", err)
		return nil, status.Error(codes.Internal, "failed to list orders")
	}

	pbOrders := make([]*pb.Order, 0, len(orders))
	for _, o := range orders {
		pbOrders = append(pbOrders, &pb.Order{
			Id:           o.ID,
			CustomerName: o.CustomerName,
			Price:        o.Price,
			Tax:          o.Tax,
			FinalPrice:   o.FinalPrice,
			CreatedAt:    o.CreatedAt,
		})
	}

	return &pb.ListOrdersResponse{Orders: pbOrders}, nil
}
