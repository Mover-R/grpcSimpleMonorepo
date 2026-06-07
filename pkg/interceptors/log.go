package interceptor

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func LoggerInterceptor(log logr.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		t := time.Now()

		resp, err = handler(ctx, req)

		log.Info(
			"request completed",
			"method", info.FullMethod,
			"code", status.Code(err),
			"request_id", ctx.Value("request_id"),
			"duration", time.Since(t),
		)

		return resp, err
	}
}
