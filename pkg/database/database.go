package database

import (
	log "github.com/sirupsen/logrus"
	"gitlab.com/bvgm/media-server/pkg/database/schema"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Database struct {
	db *sqlx.DB

	DictionaryCache
}

func (d *Database) Connect(dsn string) error {
	sql, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalln("Unable to connect to database: ", dsn, err)
	}
	d.db = sql

	d.initCache()
	// update the cache when starting
	d.updateChache()

	return err
}

var queryTopCollections = `
	SELECT DISTINCT c.* 
	FROM collection_hierarchy ch 
	JOIN collection c ON c.id = ch.parent_id 
	WHERE ch.parent_id NOT IN (SELECT children_id FROM collection_hierarchy)
	ORDER BY c.ordern 
`

var queryCollections = `
	SELECT c.* 
	FROM collection c
	JOIN collection_hierarchy ch ON ch.children_id = c.id 
	WHERE
		ch.parent_id = $1
	ORDER BY ch.ordern 
`

func (d *Database) GetCollections(id uint64) ([]schema.Collection, error) {

	var collections []schema.Collection
	var err error

	if id == 0 {
		err = d.db.Select(&collections, queryTopCollections)
	} else {
		err = d.db.Select(&collections, queryCollections, id)
	}

	return collections, err
}

func (d *Database) GetMediaItem(id uint64) (*schema.Media, error) {

	var media schema.Media

	err := d.db.QueryRowx("SELECT * FROM media WHERE id = $1", id).StructScan(&media)
	if err != nil {
		return nil, err
	}
	return &media, nil
}
