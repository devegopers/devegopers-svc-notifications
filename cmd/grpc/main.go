package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcgo "google.golang.org/grpc"

	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/contracts"
	infrastructuregrpc "devegopers-svc-notifications/internal/infrastructure/grpc"
	"devegopers-svc-notifications/internal/infrastructure/persistence"
)

func main() {
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		log.Fatal("SERVER_ADDRESS is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, shutdownRepo := initializeRepository(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownRepo(shutdownCtx); err != nil {
			log.Printf("shutdown mongo persistence: %v", err)
		}
	}()

	createService := application.NewCreateService(repo)
	updateService := application.NewUpdateService(repo)
	deleteService := application.NewDeleteService(repo)
	getService := application.NewGetService(repo)
	listService := application.NewListService(repo)

	listener, err := net.Listen("tcp", serverAddress)
	if err != nil {
		log.Fatalf("listen on %s: %v", serverAddress, err)
	}

	server := grpcgo.NewServer(
		grpcgo.ChainUnaryInterceptor(),
	)
	infrastructuregrpc.RegisternotificationServiceServer(server, infrastructuregrpc.NewServer(
		createService,
		updateService,
		deleteService,
		getService,
		listService,
	))

	errCh := make(chan error, 1)
	go func() {
		log.Printf("grpc server listening on %s", serverAddress)
		errCh <- server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		log.Printf("shutting down grpc server...")
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			server.Stop()
		}

		if err := <-errCh; err != nil && !errors.Is(err, grpcgo.ErrServerStopped) {
			log.Fatalf("grpc server error: %v", err)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpcgo.ErrServerStopped) {
			log.Fatalf("grpc server error: %v", err)
		}
	}
}

func initializeRepository(ctx context.Context) (contracts.Persistence, func(context.Context) error) {
	databaseDSN := os.Getenv("DATABASE_DSN")
	if databaseDSN == "" {
		log.Fatal("DATABASE_DSN is required")
	}

	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		log.Fatal("DATABASE_NAME is required")
	}

	databaseCollection := os.Getenv("DATABASE_COLLECTION")
	if databaseCollection == "" {
		log.Fatal("DATABASE_COLLECTION is required")
	}

	repo, err := persistence.NewMongoRepository(ctx, persistence.Config{
		URI:        databaseDSN,
		Database:   databaseName,
		Collection: databaseCollection,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		log.Fatalf("init mongo persistence: %v", err)
	}

	return repo, repo.Close
}
