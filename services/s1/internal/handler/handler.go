package handler

import (
	"context"

	"google.golang.org/grpc"

	s1pb "gen/s1"
	"s1/internal/models"
)

type Service interface {
	GetInfo(name string) (models.Info, error)
}
type Handler struct {
	s1pb.UnimplementedInfoServiceServer
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetInfo(ctx context.Context, req *s1pb.GetInfoRequest) (*s1pb.GetInfoResponse, error) {
	info, err := h.service.GetInfo(req.Name)
	if err != nil {
		return nil, err
	}
	return &s1pb.GetInfoResponse{
		Name:    info.Name,
		Surname: info.Surname,
		Age:     int32(info.Age),
	}, nil
}

func (h *Handler) Register(srv *grpc.Server) {
	s1pb.RegisterInfoServiceServer(srv, h)
}
