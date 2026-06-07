package main

import (
	"flag"
	"pkg/logger"
	grpcserver "pkg/server/grpc"

	"s2/internal/handler"
	"s2/internal/repository"
	"s2/internal/service"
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

	repo := repository.NewMockRepository()
	srv := service.NewService(repo)
	handler := handler.NewHandler(srv)

	router := grpcserver.NewServer(*cfg, grpcserver.WithService(handler), grpcserver.WithLogger(logger))

	router.Run()
}
