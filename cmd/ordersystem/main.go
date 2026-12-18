package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/truecloud-challenge/orders/internal/config"
	"github.com/truecloud-challenge/orders/internal/infra/database"
	"github.com/truecloud-challenge/orders/internal/infra/graphql/graph"
	grpcservice "github.com/truecloud-challenge/orders/internal/infra/grpc"
	"github.com/truecloud-challenge/orders/internal/infra/grpc/pb"
	"github.com/truecloud-challenge/orders/internal/infra/web"
	"github.com/truecloud-challenge/orders/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()

	// 1. Conexão com PostgreSQL aguardando prontidão para aceitar conexões.
	db, err := connectPostgresWithRetry(cfg.PostgresDSN(), 20, 2*time.Second)
	if err != nil {
		log.Fatalf("fatal: failed to connect to database: %v", err)
	}
	defer db.Close()

	// 2. Aplicação automática de migrações pendentes (fail-fast se houver erro).
	if err := database.RunMigrations(db, cfg.DBName); err != nil {
		log.Fatalf("fatal: database migration failed: %v", err)
	}
	log.Println("database migrations applied successfully")

	// 3. Composition Root: instanciação do repositório e dos casos de uso únicos.
	orderRepo := database.NewOrderRepository(db)
	createOrderUC := usecase.NewCreateOrderUseCase(orderRepo)
	listOrdersUC := usecase.NewListOrdersUseCase(orderRepo)

	// 4. Adaptador REST (net/http).
	restMux := http.NewServeMux()
	web.NewOrderHandler(createOrderUC, listOrdersUC).RegisterRoutes(restMux)
	restServer := &http.Server{
		Addr:              ":" + cfg.RESTPort,
		Handler:           restMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 5. Adaptador GraphQL (gqlgen + Playground).
	gqlMux := http.NewServeMux()
	gqlSrv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: graph.NewResolver(listOrdersUC),
	}))
	gqlMux.Handle("/", playground.Handler("TrueCloud Orders GraphQL Playground", "/query"))
	gqlMux.Handle("/query", gqlSrv)
	gqlServer := &http.Server{
		Addr:              ":" + cfg.GraphQLPort,
		Handler:           gqlMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 6. Adaptador gRPC (+ Server Reflection para facilitar uso via grpcurl/Postman).
	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, grpcservice.NewOrderService(listOrdersUC))
	reflection.Register(grpcServer)

	grpcListener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("fatal: failed to listen on gRPC port %s: %v", cfg.GRPCPort, err)
	}

	// 7. Inicialização simultânea das três interfaces com graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 3)

	go func() {
		log.Printf("REST server listening on :%s", cfg.RESTPort)
		if err := restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("rest server: %w", err)
		}
	}()

	go func() {
		log.Printf("GraphQL server listening on :%s (Playground at / and endpoint at /query)", cfg.GraphQLPort)
		if err := gqlServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("graphql server: %w", err)
		}
	}()

	go func() {
		log.Printf("gRPC server listening on :%s", cfg.GRPCPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			errCh <- fmt.Errorf("grpc server: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received, stopping servers gracefully...")
	case srvErr := <-errCh:
		log.Printf("server error received: %v", srvErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = restServer.Shutdown(shutdownCtx)
	_ = gqlServer.Shutdown(shutdownCtx)
	grpcServer.GracefulStop()
	log.Println("all servers stopped cleanly")
}

func connectPostgresWithRetry(dsn string, maxAttempts int, delay time.Duration) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sql driver: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.PingContext(pingCtx)
		cancel()
		if lastErr == nil {
			return db, nil
		}
		log.Printf("waiting for database (attempt %d/%d): %v", attempt, maxAttempts, lastErr)
		time.Sleep(delay)
	}

	_ = db.Close()
	return nil, fmt.Errorf("database unreachable after %d attempts: %w", maxAttempts, lastErr)
}
