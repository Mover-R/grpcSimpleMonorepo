package main

import (
	"flag"
	s2pb "gen/s2"
	s3pb "gen/s3"
	"pkg/logger"
	grpcserver "pkg/server/grpc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"s1/internal/clients"
	"s1/internal/handler"
	"s1/internal/service"
)

var filePath string

func parceFlags() {
	flag.StringVar(&filePath, "config", "", "path to config file")
	flag.Parse()
}

func main() {
	parceFlags()
	cfg, err := grpcserver.NewGRPCConfigFromFile(filePath)
	if err != nil {
		panic(err)
	}

	logger, err := logger.NewLoggerWithOptions(logger.WithName("s1"))
	if err != nil {
		panic(err)
	}

	connS2, _ := grpc.NewClient("s2:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	connS3, _ := grpc.NewClient("s3:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))

	// Создаём gRPC-клиенты из сгенерированного кода
	s2GrpcClient := s2pb.NewSurnameServiceClient(connS2)
	s3GrpcClient := s3pb.NewAgeServiceClient(connS3)

	surnameCli := clients.NewSurnmaeClient(s2GrpcClient)
	ageCli := clients.NewAgeClient(s3GrpcClient)

	srv := service.NewService(surnameCli, ageCli)
	handler := handler.NewHandler(srv)

	router := grpcserver.NewServer(*cfg, grpcserver.WithService(handler), grpcserver.WithLogger(logger))

	router.Run()
}
