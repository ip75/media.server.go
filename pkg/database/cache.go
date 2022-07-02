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

// generic function to find element of any dictionary with predicate matching
func findOne[E any](s []E, f func(E) bool) *E {
	for _, v := range s {
		if f(v) {
			return &v
		}
	}
	return nil
}

func (cache *DictionaryCache) FindScripture(ID uint32) *schema.Scripture {

	return findOne(cache.Scriptures, func(s schema.Scripture) bool { return s.ID == ID })
}

func (cache *DictionaryCache) FindLocation(ID uint32) *schema.Location {

	return findOne(cache.Locations, func(l schema.Location) bool { return l.ID == ID })
}

func (cache *DictionaryCache) FindCategory(ID uint32) *schema.Category {

	return findOne(cache.Categories, func(c schema.Category) bool { return c.ID == ID })
}

func (cache *DictionaryCache) FindTags(IDs []uint32) *[]schema.Tag {
	var tags []schema.Tag
	for _, tag := range IDs {

		item := findOne(cache.Tags, func(t schema.Tag) bool { return t.ID == tag })
		if item != nil {
			tags = append(tags, *item)
		}
	}
	return &tags
}
