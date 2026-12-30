package services

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"gitlab.com/bvgm/media-server/internal/database"
	"gitlab.com/bvgm/media-server/internal/env"
)

type MediaStreamer struct {
	mediaDatabase *database.Database
	config        *env.Config
	server        *http.Server
}

func NewMediaStreamer(db *database.Database, config *env.Config) *MediaStreamer {
	return &MediaStreamer{
		mediaDatabase: db,
		config:        config,
	}
}

func (ms *MediaStreamer) Serve() error {

	// https://stackoverflow.com/a/25580736/3115129

	router := mux.NewRouter()
	srv := &http.Server{
		Handler: router,
		Addr:    ms.config.General.Streamer,
		// Good practice: enforce timeouts for servers you create!
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}
	ms.server = srv

	router.HandleFunc("/audio/{ID}", ms.MediaItemStreamHandler).Methods(http.MethodGet)

	certFile := ms.config.General.TLSCertFile
	keyFile := ms.config.General.TLSKeyFile
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			return errors.New("both tls_cert_file and tls_key_file must be set")
		}
		slog.Info("audio streamer starting with TLS", "addr", ms.config.General.Streamer)
		return srv.ListenAndServeTLS(certFile, keyFile)
	}

	slog.Info("audio streamer starting without TLS", "addr", ms.config.General.Streamer)
	return srv.ListenAndServe()
}

func (ms *MediaStreamer) Shutdown(ctx context.Context) error {
	if ms.server == nil {
		return nil
	}
	return ms.server.Shutdown(ctx)
}

func (ms *MediaStreamer) MediaItemStreamHandler(w http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodGet {
		slog.Warn("unexpected method", "method", req.Method, "uri", req.URL.RequestURI())
	}

	vars := mux.Vars(req)
	mediaID := vars["ID"]

	slog.Info("stream requested", "media_id", mediaID)

	id, err := strconv.ParseUint(mediaID, 10, 64)
	if err != nil {
		slog.Error("parse media id failed", "media_id", mediaID, "error", err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// find filename in database by ID
	media, err := ms.mediaDatabase.GetMediaItemByID(id)
	if err != nil {
		slog.Error("media not found", "media_id", mediaID, "error", err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if !media.OccurrenceDate.Valid {
		slog.Error("media has no occurrence date", "media_id", mediaID, "file", media.FileUrl.String)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// generate full path to serve it to client
	pathMediaFile := filepath.Join(ms.config.General.MediaPath, media.OccurrenceDate.Time.Format("2006/01"), media.FileUrl.String)

	if _, err := os.Stat(pathMediaFile); errors.Is(err, os.ErrNotExist) {
		slog.Error("media file not found", "path", pathMediaFile, "error", err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Long tracks: clear write deadline so WriteTimeout does not cut playback.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil {
		slog.Warn("clear write deadline failed", "media_id", mediaID, "error", err)
	}

	switch strings.ToLower(filepath.Ext(pathMediaFile)) {
	case ".flac":
		w.Header().Set("Content-Type", "audio/flac")
	case ".opus":
		w.Header().Set("Content-Type", "audio/ogg; codecs=opus")
	case ".m4a":
		w.Header().Set("Content-Type", "audio/mp4")
	}

	// ServeFile sets status/headers (200 or 206 for Range) and handles Range/If-Range.
	http.ServeFile(w, req, pathMediaFile)
	slog.Info("media file served", "path", pathMediaFile)
}
