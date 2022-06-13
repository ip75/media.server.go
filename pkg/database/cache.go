package database

import (
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"gitlab.com/bvgm/media-server/pkg/database/schema"
)

type DictionaryCache struct {
	*sync.Mutex
	Scriptures []schema.Scripture
	Tags       []schema.Tag
	Locations  []schema.Location
	Categories []schema.Category
}

func (d *Database) initCache() {
	d.Mutex = &sync.Mutex{}
	cacheUpdater := time.NewTicker(24 * time.Hour)

	// dayly cache update
	go func() {
		<-cacheUpdater.C
		d.updateChache()
	}()
}

func (d *Database) updateChache() error {
	d.Lock()
	defer d.Unlock()

	var err error
	if err = d.db.Select(&d.Scriptures, "SELECT * FROM scripture ORDER BY id"); err != nil {
		log.WithFields(log.Fields{
			"error": err,
			"cache": "scriptures",
		}).Error("Unable to update cache")
	}
	log.Info("Cache of scriptures updated successfully")

	if err = d.db.Select(&d.Tags, "SELECT * FROM tag ORDER BY id"); err != nil {
		log.WithFields(log.Fields{
			"error": err,
			"cache": "tags",
		}).Error("Unable to update cache")
	}
	log.Info("Cache of tags updated successfully")

	if err = d.db.Select(&d.Locations, "SELECT * FROM location ORDER BY id"); err != nil {
		log.WithFields(log.Fields{
			"error": err,
			"cache": "locations",
		}).Error("Unable to update cache")
	}
	log.Info("Cache of locations updated successfully")

	if err = d.db.Select(&d.Categories, "SELECT * FROM category ORDER BY id"); err != nil {
		log.WithFields(log.Fields{
			"error": err,
			"cache": "categories",
		}).Error("Unable to update cache")
	}
	log.Info("Cache of categories updated successfully")
	return err
}
