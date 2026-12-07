package services

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
	"gitlab.com/bvgm/media-server/internal/env"
	"gitlab.com/bvgm/media-server/internal/database"
)

type MediaStreamer struct {
	mediaDatabase *database.Database
	config        *env.Config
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

	router.HandleFunc("/audio/{ID}", ms.MediaItemStreamHandler).Methods(http.MethodGet)

	return srv.ListenAndServe()
}

func (ms *MediaStreamer) MediaItemStreamHandler(w http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodGet {
		log.Warn("Someone requests '", req.Method, "' instead of GET: ", req.URL.RequestURI())
	}

	vars := mux.Vars(req)
	mediaID := vars["ID"]

	log.Info("let's make stream for: " + mediaID)

	id, err := strconv.ParseUint(mediaID, 10, 64)
	if err != nil {
		log.Errorf("Parsing media ID '%s' failed: %v", mediaID, err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// find filename in database by ID
	media, err := ms.mediaDatabase.GetMediaItemByID(id)
	if err != nil {
		log.Errorf("Unable to find media with ID '%s': %v", mediaID, err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if !media.OccurrenceDate.Valid {
		log.Errorf("media file %s (%s) : no occurrence date in database", media.FileUrl.String, mediaID)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// generate full path to serve it to client
	pathMediaFile := filepath.Join(ms.config.General.MediaPath, media.Type.String, media.OccurrenceDate.Time.Format("2006/01"), media.FileUrl.String)

	if _, err := os.Stat(pathMediaFile); errors.Is(err, os.ErrNotExist) {
		log.Errorf("Unable to find media file '%s': %v", pathMediaFile, err)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)

	// find url by ID and ServeFile.
	http.ServeFile(w, req, pathMediaFile)
	log.Info("media file '" + pathMediaFile + "' served")
}

