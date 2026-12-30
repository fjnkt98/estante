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
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["kind"] != "usage" {
		t.Fatalf("kind = %v", got["kind"])
	}
	if got["event_id"] != eventID.String() {
		t.Fatalf("event_id = %v", got["event_id"])
	}
	if got["tenant_id"] != tenantID.String() {
		t.Fatalf("tenant_id = %v", got["tenant_id"])
	}
	if got["rpc"] != "/estante.catalog.v1.CatalogService/GetProduct" {
		t.Fatalf("rpc = %v", got["rpc"])
	}
	if got["status"] != "OK" {
		t.Fatalf("status = %v", got["status"])
	}
	if got["occurred_at"] != now.Format(time.RFC3339Nano) {
		t.Fatalf("occurred_at = %v", got["occurred_at"])
	}
}

func TestUnaryRecordsFailedRequestStatus(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	rec := NewRecorder(log, clock.Fixed{T: time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC)}, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-000000000042")})
	_, err := rec.Unary()(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/estante.catalog.v1.CatalogService/CreateProduct"}, func(context.Context, any) (any, error) {
		return nil, status.Error(codes.Unauthenticated, "missing credentials")
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("err = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "Unauthenticated" {
		t.Fatalf("status = %v", got["status"])
	}
	if got["tenant_id"] != "" {
		t.Fatalf("tenant_id = %v", got["tenant_id"])
	}
}
