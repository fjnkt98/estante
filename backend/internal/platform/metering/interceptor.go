package metering

import (
	"context"
	"log/slog"
	"time"

	billingdomain "github.com/fjnkt98/estante/backend/internal/domain/billing"
	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type ctxKey struct{}

type capture struct {
	tenantID uuid.UUID
}

func WithCapture(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, &capture{})
}

func SetTenant(ctx context.Context, tenantID uuid.UUID) {
	if c, ok := ctx.Value(ctxKey{}).(*capture); ok {
		c.tenantID = tenantID
	}
}

type Recorder struct {
	log   *slog.Logger
	clock clock.Clock
	ids   ids.Source
}

func NewRecorder(log *slog.Logger, clk clock.Clock, idSrc ids.Source) *Recorder {
	return &Recorder{log: log, clock: clk, ids: idSrc}
}

func (r *Recorder) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = WithCapture(ctx)
		resp, err := handler(ctx, req)
		r.record(ctx, info.FullMethod, err)
		return resp, err
	}
}

func (r *Recorder) record(ctx context.Context, rpc string, err error) {
	tenantID := uuid.Nil
	if c, ok := ctx.Value(ctxKey{}).(*capture); ok {
		tenantID = c.tenantID
	}
	event := billingdomain.NewEvent(r.ids.New(), tenantID, rpc, status.Code(err).String(), r.clock.Now())
	r.log.Info("usage",
		"kind", "usage",
		"event_id", event.ID.String(),
		"tenant_id", tenantIDString(event.TenantID),
		"rpc", event.RPC,
		"status", event.Status,
		"occurred_at", event.OccurredAt.Format(time.RFC3339Nano),
	)
}

func tenantIDString(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}
