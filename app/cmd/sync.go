package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/bvgm/media-server/internal/database"
	"gitlab.com/bvgm/media-server/internal/env"
	"gitlab.com/bvgm/media-server/internal/semantic"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Manage semantic index synchronization",
}

var syncStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start sync from scratch (deletes existing Qdrant collection data)",
	Run: func(cmd *cobra.Command, args []string) {
		runSync(true)
	},
}

var syncContinueCmd = &cobra.Command{
	Use:   "continue",
	Short: "Continue sync (index only missing media items)",
	Run: func(cmd *cobra.Command, args []string) {
		runSync(false)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.AddCommand(syncStartCmd)
	syncCmd.AddCommand(syncContinueCmd)
}

func runSync(fresh bool) {
	config := env.GetConfig()
	lockPath := filepath.Join(os.TempDir(), "mediaserver-semantic-sync.lock")
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			slog.Error("semantic sync is already running (or stale lock exists)", "lock", lockPath)
			os.Exit(1)
		}
		slog.Error("unable to create sync lock", "lock", lockPath, "error", err)
		os.Exit(1)
	}
	fmt.Fprintf(lock, "pid=%d\nstarted_at=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	_ = lock.Close()
	defer os.Remove(lockPath)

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
	if !semanticClient.Enabled() {
		slog.Error("semantic sync is not configured (qdrant/embeddings settings required)")
		os.Exit(1)
	}

	var db database.Database
	if err := db.Connect(config.PostgreSQL.DSN); err != nil {
		slog.Error("unable to connect to database", "dsn", redactDSN(config.PostgreSQL.DSN), "error", err)
		os.Exit(1)
	}

	items, err := db.GetSemanticIndexMedia()
	if err != nil {
		slog.Error("semantic index load failed", "error", err)
		os.Exit(1)
	}

	indexTimeout := time.Duration(config.Qdrant.IndexTimeoutSeconds) * time.Second
	if indexTimeout <= 0 {
		indexTimeout = 30 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), indexTimeout)
	defer cancel()

	if fresh {
		slog.Info("semantic sync start: deleting existing collection", "collection", config.Qdrant.Collection)
		if err := semanticClient.DeleteCollection(ctx); err != nil {
			slog.Error("delete qdrant collection failed", "error", err)
			os.Exit(1)
		}
	}

	if err := semanticClient.IndexMediaTexts(ctx, items); err != nil {
		slog.Error("semantic indexing failed", "error", err)
		os.Exit(1)
	}
	slog.Info("semantic sync completed")
}
