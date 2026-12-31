package cmd

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/database"
	"gitlab.com/bvgm/media-server/internal/env"
	"gitlab.com/bvgm/media-server/internal/semantic"
	"gitlab.com/bvgm/media-server/internal/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the server",
	Long: `Start the server with gRPC interface to accept clients requests.
        For example:

        server serve`,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("start server")
		launchServer()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.PersistentFlags().String("background", "", "Run service in daemon mode")

	// Here you will define your flags and configuration settings.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

var dsnPasswordKV = regexp.MustCompile(`(?i)(\bpassword\s*=\s*)([^\s]+)`)

func redactDSN(dsn string) string {
	u, err := url.Parse(dsn)
	if err == nil && u.Scheme != "" && u.User != nil {
		if _, ok := u.User.Password(); ok {
			return u.Redacted()
		}
		return u.String()
	}
	// key=value DSN form: mask password=...
	if loc := dsnPasswordKV.FindStringSubmatchIndex(dsn); loc != nil {
		return dsn[:loc[4]] + "*****" + dsn[loc[5]:]
	}
	if err != nil {
		return "<invalid-dsn>"
	}
	return dsn
}

func launchServer() {

	// get configuration from config file
	config := env.GetConfig()
	listener, err := net.Listen("tcp", config.General.Listen)
	if err != nil {
		slog.Error("failed to listen", "error", err)
		os.Exit(1)
	}

	// initialize database connection
	var database database.Database
	if err = database.Connect(config.PostgreSQL.DSN); err != nil {
		slog.Error("unable to connect to database", "dsn", redactDSN(config.PostgreSQL.DSN), "error", err)
		os.Exit(1)
	}

	var opts []grpc.ServerOption
	certFile := config.General.TLSCertFile
	keyFile := config.General.TLSKeyFile
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			slog.Error("both tls_cert_file and tls_key_file must be set")
			os.Exit(1)
		}
		creds, err := credentials.NewServerTLSFromFile(certFile, keyFile)
		if err != nil {
			slog.Error("failed to load TLS credentials", "error", err)
			os.Exit(1)
		}
		opts = append(opts, grpc.Creds(creds))
		slog.Info("gRPC server starting with TLS", "addr", config.General.Listen)
	} else {
		slog.Info("gRPC server starting without TLS", "addr", config.General.Listen)
	}

	semanticClient := semantic.New(semantic.Config{
		QdrantHost:       config.Qdrant.Host,
		QdrantPort:       config.Qdrant.Port,
		QdrantCollection: config.Qdrant.Collection,
		QdrantAPIKey:     config.Qdrant.APIKey,
		QdrantUseTLS:     config.Qdrant.UseTLS,
		EmbeddingsURL:    config.Embeddings.BaseURL,
		EmbeddingsModel:  config.Embeddings.Model,
		QueryInstruction: config.Embeddings.QueryInstruction,
		Timeout:          time.Duration(config.Embeddings.TimeoutSeconds) * time.Second,
		SearchTimeout:    time.Duration(config.Qdrant.SearchTimeoutSeconds) * time.Second,
		ScoreThreshold:   config.Qdrant.ScoreThreshold,
	})

	grpcServer := grpc.NewServer(opts...)
	pb.RegisterMediaServiceServer(grpcServer, services.NewMediaServer(&database, semanticClient))
	pb.RegisterUserServiceServer(grpcServer, services.NewUserServer(&database))
	pb.RegisterConfigServiceServer(grpcServer, services.NewConfigServer(config))

	streamer := services.NewMediaStreamer(&database, config)
	errCh := make(chan error, 2)

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			errCh <- err
		}
	}()

	go func() {
		if err := streamer.Serve(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		slog.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		slog.Error("server stopped unexpectedly", "error", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := streamer.Shutdown(ctx); err != nil {
		slog.Error("audio streamer shutdown failed", "error", err)
	}

	grpcDone := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(grpcDone)
	}()
	select {
	case <-grpcDone:
	case <-ctx.Done():
		slog.Warn("grpc graceful stop timeout, forcing stop")
		grpcServer.Stop()
	}
	slog.Info("server stopped")
}
