package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/estante/catalog/v1"
	consolev1 "github.com/fjnkt98/estante/api/gen/go/estante/console/v1"
	searchv1 "github.com/fjnkt98/estante/api/gen/go/estante/search/v1"
	"github.com/fjnkt98/estante/backend/internal/config"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/fjnkt98/estante/backend/internal/platform/logging"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/fjnkt98/estante/backend/internal/platform/usage"
	"github.com/fjnkt98/estante/backend/internal/platform/validate"
	catalogpresentation "github.com/fjnkt98/estante/backend/internal/presentation/catalog"
	consolepresentation "github.com/fjnkt98/estante/backend/internal/presentation/console"
	searchpresentation "github.com/fjnkt98/estante/backend/internal/presentation/search"
	catalogrepository "github.com/fjnkt98/estante/backend/internal/repository/catalog"
	consolerepository "github.com/fjnkt98/estante/backend/internal/repository/console"
	searchrepository "github.com/fjnkt98/estante/backend/internal/repository/search"
	catalogusecase "github.com/fjnkt98/estante/backend/internal/usecase/catalog"
	consoleusecase "github.com/fjnkt98/estante/backend/internal/usecase/console"
	searchusecase "github.com/fjnkt98/estante/backend/internal/usecase/search"
	"github.com/fjnkt98/estante/observability"
	"github.com/urfave/cli/v3"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cmd := &cli.Command{
		Name:   "api",
		Usage:  "run the backend gRPC API",
		Flags:  append(config.APIFlags(), observability.Flags()...),
		Action: run,
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("api", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(ctx, "estante-api", observability.Load(cmd))
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg, err := config.LoadAPI(cmd)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	var verifier *auth.JWTVerifier
	if cfg.CognitoJWKSURL != "" && cfg.CognitoIssuer != "" {
		verifier, err = auth.NewJWTVerifier(ctx, cfg.CognitoJWKSURL, cfg.CognitoIssuer, cfg.CognitoAudience)
		if err != nil {
			return err
		}
	}

	authn := auth.NewInterceptor(db.Queries(), verifier)
	usageLog := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	usageRec := usage.NewRecorder(usageLog, clock.System{}, ids.V7{})
	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			usageRec.Unary(),
			logging.Unary(log),
			validate.Unary(),
			authn.Unary(),
		),
	)

	catalogUC := catalogusecase.New(catalogrepository.NewProducts(db), clock.System{}, ids.V7{})
	catalogv1.RegisterCatalogServiceServer(server, catalogpresentation.NewCatalogServer(catalogUC))
	searchUC := searchusecase.New(searchrepository.NewProducts(db))
	searchv1.RegisterSearchServiceServer(server, searchpresentation.NewSearchServer(searchUC))
	consoleUC := consoleusecase.New(consolerepository.NewMemberships(db))
	consolev1.RegisterConsoleServiceServer(server, consolepresentation.NewConsoleServer(consoleUC))
	healthpb.RegisterHealthServer(server, health.NewServer())
	reflection.Register(server)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()
	log.Info("api listening", "addr", cfg.GRPCAddr)
	return server.Serve(lis)
}
