package database

import (
	"log/slog"
	"sync"
	"time"

	"gitlab.com/bvgm/media-server/internal/database/schema"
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
	if err := d.updateChache(); err != nil {
		slog.Error("initial cache load failed", "error", err)
	}

	cacheUpdater := time.NewTicker(24 * time.Hour)
	go func() {
		for range cacheUpdater.C {
			if err := d.updateChache(); err != nil {
				slog.Error("cache refresh failed", "error", err)
			}
		}
	}()
}

func (d *Database) updateChache() error {
	d.Lock()
	defer d.Unlock()

	var err error
	if err = d.Select(&d.Scriptures, "SELECT * FROM scripture ORDER BY id"); err != nil {
		slog.Error("unable to update cache", "cache", "scriptures", "error", err)
	} else {
		slog.Info("cache updated", "cache", "scriptures")
	}

	if err = d.Select(&d.Tags, "SELECT * FROM tag ORDER BY id"); err != nil {
		slog.Error("unable to update cache", "cache", "tags", "error", err)
	} else {
		slog.Info("cache updated", "cache", "tags")
	}

	if err = d.Select(&d.Locations, "SELECT * FROM location ORDER BY id"); err != nil {
		slog.Error("unable to update cache", "cache", "locations", "error", err)
	} else {
		slog.Info("cache updated", "cache", "locations")
	}

	if err = d.Select(&d.Categories, "SELECT * FROM category ORDER BY id"); err != nil {
		slog.Error("unable to update cache", "cache", "categories", "error", err)
	} else {
		slog.Info("cache updated", "cache", "categories")
	}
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
