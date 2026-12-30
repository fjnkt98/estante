package logging

import (
	"context"
	"log/slog"
	"time"

	"github.com/fjnkt98/estante/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func Unary(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		traceID, spanID := observability.TraceIDs(ctx)
		log.Info("rpc",
			"method", info.FullMethod,
			"code", status.Code(err).String(),
			"duration_ms", time.Since(start).Milliseconds(),
			"trace_id", traceID,
			"span_id", spanID,
		)
		return resp, err
	}
}
