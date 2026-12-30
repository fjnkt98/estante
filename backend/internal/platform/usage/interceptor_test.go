package usage

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUnaryRecordsOneUsageEvent(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	eventID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000041")
	tenantID := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	now := time.Date(2026, 12, 30, 18, 1, 2, 0, time.UTC)
	rec := NewRecorder(log, clock.Fixed{T: now}, ids.Fixed{ID: eventID})

	_, err := rec.Unary()(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/estante.catalog.v1.CatalogService/GetProduct"}, func(ctx context.Context, _ any) (any, error) {
		SetTenant(ctx, tenantID)
		return "ok", nil
	})
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.Equal(t, "usage", got["kind"])
	assert.Equal(t, eventID.String(), got["event_id"])
	assert.Equal(t, tenantID.String(), got["tenant_id"])
	assert.Equal(t, "/estante.catalog.v1.CatalogService/GetProduct", got["rpc"])
	assert.Equal(t, "OK", got["status"])
	assert.Equal(t, now.Format(time.RFC3339Nano), got["occurred_at"])
}

func TestUnaryRecordsFailedRequestStatus(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	rec := NewRecorder(log, clock.Fixed{T: time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)}, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-000000000042")})
	_, err := rec.Unary()(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/estante.catalog.v1.CatalogService/CreateProduct"}, func(context.Context, any) (any, error) {
		return nil, status.Error(codes.Unauthenticated, "missing credentials")
	})
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.Equal(t, "Unauthenticated", got["status"])
	assert.Equal(t, "", got["tenant_id"])
}
