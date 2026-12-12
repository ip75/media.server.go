package database

import (
	"fmt"
	"log/slog"
	"strings"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/database/schema"

	_ "github.com/jackc/pgx/v5/stdlib" // install pgx postgresql driver that supports interval values
	"github.com/jmoiron/sqlx"
	// _ "github.com/lib/pq"
)

const (
	defaultPaseSize uint32 = 100
)

// whitelists for dynamic SQL ordering — request enums are validated here,
// never interpolated into SQL verbatim (AGENTS.md: SQL injection rule)
var orderColumns = map[pb.OrderBy]string{
	pb.OrderBy_verse:   "ms.verse",
	pb.OrderBy_canto:   "ms.canto",
	pb.OrderBy_chapter: "ms.chapter",
	pb.OrderBy_date:    "m.occurrence_date",
}

var orderDirections = map[pb.Direction]string{
	pb.Direction_ASC:  "ASC",
	pb.Direction_DESC: "DESC",
}

type Database struct {
	*sqlx.DB
	DictionaryCache
}

func (d *Database) Connect(dsn string) error {

	sql, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		slog.Error("unable to connect to database", "error", err)
		return err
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
		ORDER BY cm.ordern` // TODO: convert m.duration interval type into nanoseconds to get it in protobuf like a duration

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

	queryMediaAttributes = `
		SELECT 
			md.id, 
			md.data_type, 
			md.value 
		FROM media_data md 
		WHERE md.media_id = $1`

	queryMediaTagsBatch = `
		SELECT mt.media_id, t.id, t.name 
		FROM media_tag mt
		JOIN tag t ON t.id = mt.tag_id 
		WHERE mt.media_id IN (?)`

	queryMediaAttributesBatch = `
		SELECT md.media_id, md.id, md.data_type, md.value 
		FROM media_data md 
		WHERE md.media_id IN (?)`

	queryMediaScripturesBatch = `
		SELECT 
			ms.media_id,
			s.id,
			s."name",
			s.description,
			ms.canto,
			ms.chapter,
			ms.verse 
		FROM media_scripture ms 
		JOIN scripture s ON s.id = ms.scripture_id 
		WHERE ms.media_id IN (?)`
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

// show http://jmoiron.github.io/sqlx/ to operate with sqlx
func (d *Database) GetFilteredMediaItems(filter *pb.MediaFilter) ([]schema.Media, error) {
	query, params, err := buildFilteredMediaItemsQuery(filter)
	if err != nil {
		return nil, err
	}

	query, args, err := sqlx.Named(query, params)
	if err != nil {
		return nil, err
	}

	query, args, err = sqlx.In(query, args...)
	if err != nil {
		return nil, err
	}

	query = d.Rebind(query)

	filtered := []schema.FilteredMedia{}
	if err := d.Select(&filtered, query, args...); err != nil {
		return nil, err
	}

	var result []schema.Media
	for _, m := range filtered {
		result = append(result, m.Media)
	}

	return result, nil
}

func buildFilteredMediaItemsQuery(filter *pb.MediaFilter) (string, map[string]any, error) {
	query := `
		SELECT 
			DISTINCT m.*, ms.canto, ms.chapter, ms.verse, ms.scripture_id
		FROM media m 
		LEFT JOIN collection_media cm ON m.id  = cm.media_id
		LEFT JOIN media_scripture ms ON m.id  = ms.media_id 
		LEFT JOIN category c ON m.category_id = c.id
		LEFT join media_data md ON md.media_id = m.id
		LEFT join media_tag mt ON mt.media_id = m.id
		WHERE
		`

	params := make(map[string]any)

	query += "TRUE\n"
	// MediaType has no UNSPECIFIED=0 (audio=0), so proto default is ambiguous.
	// Apply type filter only for explicit non-zero values.
	if filter.Type != pb.MediaType_audio {
		params["type"] = pb.MediaType_name[int32(filter.Type)]
		query += "AND m.type = :type\n"
	}

	if filter.Title != "" {
		params["title"] = filter.Title
		query += "AND m.title ~ :title\n"
	}

	if filter.CollectionId != 0 {
		params["collection_id"] = filter.CollectionId
		query += "AND cm.collection_id = :collection_id\n"
	}

	if filter.ScriptureId != 0 {
		params["scripture_id"] = filter.ScriptureId
		query += "AND ms.scripture_id = :scripture_id\n"
	}

	if filter.CategoryId != 0 {
		params["category_id"] = filter.CategoryId
		query += "AND c.category_id = :category_id\n"
	}

	if filter.LanguageId != 0 {
		params["language"] = pb.Language_name[filter.LanguageId]
		query += "AND m.language = :language\n"
	}

	if filter.LocationId != 0 {
		params["location_id"] = filter.LocationId
		query += "AND m.location_id = :location_id\n"
	}

	// array filters
	if len(filter.Tags) != 0 {
		params["tags"] = filter.Tags
		query += "AND mt.tag_id IN (:tags)\n"
	}

	if len(filter.Chapters) != 0 {
		params["chapters"] = filter.Chapters
		query += "AND ms.chapter IN (:chapters)\n"
	}

	if len(filter.Cantos) != 0 {
		params["cantos"] = filter.Cantos
		query += "AND ms.canto IN (:cantos)\n"
	}

	if len(filter.Verses) != 0 {
		params["verses"] = filter.Verses
		query += "AND ms.verse IN (:verses)\n"
	}

	// date filter
	if filter.DateFrom != nil {
		params["date_from"] = filter.DateFrom.AsTime()
		query += "AND m.occurrence_date >= :date_from\n"
	}

	if filter.DateTo != nil {
		params["date_to"] = filter.DateTo.AsTime()
		query += "AND m.occurrence_date <= :date_to\n"
	}

	// boolean filters
	if filter.WithVideo {
		query += "AND md.data_type = 'video'\n" // if we set type 'video'::public.media_data_type sqlx removes one colon and query will fail
	}

	if filter.WithTranscript {
		query += "AND m.text IS NOT NULL\n"
	}

	// ordering and direction — whitelist only, never interpolate request strings into SQL
	if filter.OrderBy != pb.OrderBy_none {
		column, ok := orderColumns[filter.OrderBy]
		if !ok {
			return "", nil, fmt.Errorf("unknown order_by: %v", filter.OrderBy)
		}
		direction, ok := orderDirections[filter.Direction]
		if !ok {
			return "", nil, fmt.Errorf("unknown direction: %v", filter.Direction)
		}
		query += fmt.Sprintf("ORDER BY %s %s\n", column, direction)
	}

	// pagination
	if filter.PageSize == 0 {
		filter.PageSize = defaultPaseSize
	}

	query += "OFFSET :offset\n"
	params["offset"] = filter.PageNumber * filter.PageSize

	query += "LIMIT :limit\n"
	params["limit"] = filter.PageSize

	return query, params, nil
}

func (d *Database) GetMediaItemByID(id uint64) (*schema.Media, error) {

	var media schema.Media

	err := d.QueryRowx("SELECT * FROM media WHERE id = $1", id).StructScan(&media)
	if err != nil {
		return nil, err
	}
	return &media, nil
}

func (d *Database) GetMediaTagsBatch(mediaIDs []uint64) (map[uint64][]*pb.Tag, error) {
	if len(mediaIDs) == 0 {
		return map[uint64][]*pb.Tag{}, nil
	}
	query, args, err := sqlx.In(queryMediaTagsBatch, mediaIDs)
	if err != nil {
		return nil, err
	}
	query = d.Rebind(query)

	type tagRow struct {
		MediaID uint64 `db:"media_id"`
		schema.Tag
	}
	var rows []tagRow
	if err := d.Select(&rows, query, args...); err != nil {
		return nil, err
	}

	result := map[uint64][]*pb.Tag{}
	for _, r := range rows {
		result[r.MediaID] = append(result[r.MediaID], &pb.Tag{ID: uint64(r.ID), Name: r.Name})
	}
	return result, nil
}

func (d *Database) GetMediaAttributesBatch(mediaIDs []uint64) (map[uint64][]*pb.MediaAttribute, error) {
	if len(mediaIDs) == 0 {
		return map[uint64][]*pb.MediaAttribute{}, nil
	}
	query, args, err := sqlx.In(queryMediaAttributesBatch, mediaIDs)
	if err != nil {
		return nil, err
	}
	query = d.Rebind(query)

	type attrRow struct {
		MediaID uint64 `db:"media_id"`
		schema.MediaAttribute
	}
	var rows []attrRow
	if err := d.Select(&rows, query, args...); err != nil {
		return nil, err
	}

	result := map[uint64][]*pb.MediaAttribute{}
	for _, r := range rows {
		result[r.MediaID] = append(result[r.MediaID], &pb.MediaAttribute{
			ID:    uint64(r.ID.Uint32),
			Type:  pb.MediaAttributeType(pb.MediaAttributeType_value[r.Type.String]),
			Value: r.Value.String,
		})
	}
	return result, nil
}

func (d *Database) GetMediaScripturesBatch(mediaIDs []uint64) (map[uint64][]*pb.MediaScripture, error) {
	if len(mediaIDs) == 0 {
		return map[uint64][]*pb.MediaScripture{}, nil
	}
	query, args, err := sqlx.In(queryMediaScripturesBatch, mediaIDs)
	if err != nil {
		return nil, err
	}
	query = d.Rebind(query)

	type scriptureRow struct {
		MediaID uint64 `db:"media_id"`
		schema.MediaScripture
	}
	var rows []scriptureRow
	if err := d.Select(&rows, query, args...); err != nil {
		return nil, err
	}

	result := map[uint64][]*pb.MediaScripture{}
	for _, r := range rows {
		result[r.MediaID] = append(result[r.MediaID], &pb.MediaScripture{
			Id:          uint64(r.ID.Uint32),
			Name:        r.Name.String,
			Description: r.Description.String,
			Canto:       r.Canto.Int32,
			Chapter:     r.Chapter.Int32,
			Verse:       r.Verse.Int32,
		})
	}
	return result, nil
}

func (d *Database) GetTags(tokens []string, pageNumber, pageSize uint32) ([]schema.Tag, error) {
	if pageSize == 0 || pageSize > defaultPaseSize {
		pageSize = defaultPaseSize
	}

	query := "SELECT id, name FROM tag WHERE TRUE"
	params := map[string]any{}

	arg := 0
	for _, t := range tokens {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		k := fmt.Sprintf("token_%d", arg)
		params[k] = "%" + t + "%"
		query += fmt.Sprintf(" AND name ILIKE :%s", k)
		arg++
	}

	query += " ORDER BY name OFFSET :offset LIMIT :limit"
	params["offset"] = uint64(pageNumber) * uint64(pageSize)
	params["limit"] = pageSize

	query, args, err := sqlx.Named(query, params)
	if err != nil {
		return nil, err
	}
	query = d.Rebind(query)

	tags := []schema.Tag{}
	if err := d.Select(&tags, query, args...); err != nil {
		return nil, err
	}
	return tags, nil
}
