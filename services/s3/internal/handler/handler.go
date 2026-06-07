package handler

import (
	"context"

	"google.golang.org/grpc"

	s3pb "gen/s3"
)

type Service interface {
	GetAge(name string) (int, error)
}
type Handler struct {
	s3pb.UnimplementedAgeServiceServer
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetAge(ctx context.Context, req *s3pb.GetAgeRequest) (*s3pb.GetAgeResponse, error) {
	age, err := h.service.GetAge(req.Name)
	if err != nil {
		return nil, err
	}
	return &s3pb.GetAgeResponse{
		Age: int32(age),
	}, nil
}

func (h *Handler) Register(srv *grpc.Server) {
	s3pb.RegisterAgeServiceServer(srv, h)
}
