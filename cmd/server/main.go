package main

import (
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"cascadeService/cascadeService/gen/rankerpb"
	"cascadeService/config"
	"cascadeService/internal/service"
	"cascadeService/pkg/logger"
	"cascadeService/pkg/metrics"
)

func main() {
	logger.InitLogger()
	logger.Log.Info("Logger initialized")

	metrics.InitMetrics()
	logger.Log.Info("Prometheus metrics initialized on :2112")

	cfg := config.LoadConfig()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		logger.Log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	rankerpb.RegisterRankerServer(grpcServer, service.NewRankerService(cfg))
	reflection.Register(grpcServer)

	logger.Log.Info("🚀 gRPC server running on port 50051...")
	if err := grpcServer.Serve(lis); err != nil {
		logger.Log.Fatalf("Failed to serve: %v", err)
	}
}
