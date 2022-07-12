package database

import (
	log "github.com/sirupsen/logrus"
	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/pkg/database/schema"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Database struct {
	*sqlx.DB

	DictionaryCache
}

func (d *Database) Connect(dsn string) error {
	sql, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalln("Unable to connect to database: ", dsn, err)
	}
	d.DB = sql

	d.initCache()
	// update the cache when starting
	d.updateChache()

	return err
}

const (
	queryGetMediaListByCollectionID = `
		SELECT m.* 
		FROM media m
		JOIN collection_media cm ON cm.media_id = m.id 
		WHERE cm.collection_id = $1
		ORDER BY cm.ordern`

	queryCollections = `
		SELECT c.* 
		FROM collection c
		JOIN collection_hierarchy ch ON ch.children_id = c.id 
		WHERE
			ch.parent_id = $1
		ORDER BY ch.ordern`

	queryTopCollections = `
		SELECT DISTINCT c.* 
		FROM collection_hierarchy ch 
		JOIN collection c ON c.id = ch.parent_id 
		WHERE ch.parent_id NOT IN (SELECT children_id FROM collection_hierarchy)
		ORDER BY c.ordern`

	queryMediaTags = `
		SELECT t.* 
		FROM media_tag mt
		JOIN tag t ON t.id = mt.tag_id 
		WHERE mt.media_id = $1`

	queryMediaScriptures = `
		SELECT 
			s.id,
			s."name",
			s.description,
			ms.canto,
			ms.chapter,
			ms.verse 
		FROM media_scripture ms 
		JOIN scripture s ON s.id = ms.scripture_id 
		WHERE ms.media_id = $1`

	queryMediaAttributes = `SELECT md.id, md.data_type, md.value FROM media_data md WHERE md.media_id = $1`
)

func (d *Database) GetCollections(id uint64) ([]schema.Collection, error) {

	var collections []schema.Collection
	var err error

	if id == 0 {
		err = d.Select(&collections, queryTopCollections)
	} else {
		err = d.Select(&collections, queryCollections, id)
	}

	return collections, err
}

func (d *Database) GetCollectionMediaItems(collectionID uint64) ([]schema.Media, error) {

	result := []schema.Media{}

	if err := d.Select(&result, queryGetMediaListByCollectionID, collectionID); err != nil {
		return nil, err
	}

	return result, nil
}

func (d *Database) GetFilteredMediaItems(filter *pb.MediaFilter) ([]schema.Media, error) {
	return nil, nil
}

func (d *Database) GetMediaItemByID(id uint64) (*schema.Media, error) {

	var media schema.Media

	err := d.QueryRowx("SELECT * FROM media WHERE id = $1", id).StructScan(&media)
	if err != nil {
		return nil, err
	}
	return &media, nil
}
