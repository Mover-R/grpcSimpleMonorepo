package handler

import (
	"context"

	"google.golang.org/grpc"

	s2pb "gen/s2"
)

type Service interface {
	GetSurname(name string) (string, error)
}
type Handler struct {
	s2pb.UnimplementedSurnameServiceServer
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetSurnme(ctx context.Context, req *s2pb.GetSurnmeRequest) (*s2pb.GetSurnmeResponse, error) {
	surname, err := h.service.GetSurname(req.Name)
	if err != nil {
		return nil, err
	}
	return &s2pb.GetSurnmeResponse{
		Surname: surname,
	}, nil
}

func (h *Handler) Register(srv *grpc.Server) {
	s2pb.RegisterSurnameServiceServer(srv, h)
}
