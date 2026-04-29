package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dift_backend_auth_go/identity-service/config"
	adaptergrpc "dift_backend_auth_go/identity-service/internal/adapter/grpc"
	adapterhttp "dift_backend_auth_go/identity-service/internal/adapter/http"
	repositoryadapter "dift_backend_auth_go/identity-service/internal/adapter/repository"
	"dift_backend_auth_go/identity-service/internal/integration/postgres"
	"dift_backend_auth_go/identity-service/internal/servicecore"
	"dift_backend_auth_go/identity-service/internal/wrapper"
	identitypb "dift_backend_auth_go/identity-service/proto/pb/identity"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := postgres.New(cfg)
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}
	defer db.Close()

	repo := repositoryadapter.NewPostgresIdentityRepository(db, cfg.Identity.DefaultRole)

	grpcLis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatalf("failed to listen gRPC: %v", err)
	}
	grpcServer := grpc.NewServer()
	identitypb.RegisterIdentityServiceServer(grpcServer, adaptergrpc.NewIdentityGRPCServer(repo))

	r := gin.New()
	servicecore.UseDefaultMiddlewares(r)
	r.Use(adapterhttp.RequestID(), adapterhttp.Recovery())
	r.GET("/health", adapterhttp.Health(repo))
	r.GET("/ready", adapterhttp.Health(repo))
	r.GET("/metrics", gin.WrapF(wrapper.MetricsHandler()))

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.HTTPPort),
		Handler:           r,
		ReadHeaderTimeout: time.Duration(cfg.Server.ReadTimeoutSec) * time.Second,
		ReadTimeout:       time.Duration(cfg.Server.ReadTimeoutSec) * time.Second,
		WriteTimeout:      time.Duration(cfg.Server.WriteTimeoutSec) * time.Second,
		IdleTimeout:       time.Duration(cfg.Server.IdleTimeoutSec) * time.Second,
	}

	go func() {
		log.Printf("identity-service HTTP started on :%d", cfg.Server.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("http server stopped: %v", err)
		}
	}()

	go func() {
		log.Printf("identity-service gRPC started on :%d", cfg.Server.GRPCPort)
		if err := grpcServer.Serve(grpcLis); err != nil {
			log.Printf("grpc server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownSec)*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	grpcServer.GracefulStop()
}
