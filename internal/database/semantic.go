package database

import (
	"github.com/jmoiron/sqlx"
	"gitlab.com/bvgm/media-server/internal/database/schema"
	"gitlab.com/bvgm/media-server/internal/semantic"
)

func (d *Database) GetSemanticIndexMedia() ([]semantic.MediaText, error) {
	rows := []struct {
		ID    uint64 `db:"id"`
		Title string `db:"title"`
		Year  int    `db:"year"`
		Text  string `db:"text"`
	}{}
	query := `
		SELECT id, COALESCE(title, '') AS title, EXTRACT(YEAR FROM occurrence_date)::int AS year, text
		FROM media
		WHERE text IS NOT NULL AND text <> ''
		  AND EXTRACT(YEAR FROM occurrence_date)::int IN (2020, 2009, 2008, 2007)
		ORDER BY id`
	if err := d.Select(&rows, query); err != nil {
		return nil, err
	}
	out := make([]semantic.MediaText, 0, len(rows))
	for _, r := range rows {
		out = append(out, semantic.MediaText{ID: r.ID, Title: r.Title, Year: r.Year, Text: r.Text})
	}
	return out, nil
}

func (d *Database) GetMediaItemsByIDs(ids []uint64) ([]schema.Media, error) {
	if len(ids) == 0 {
		return []schema.Media{}, nil
	}
	query, args, err := sqlx.In(`SELECT * FROM media WHERE id IN (?)`, ids)
	if err != nil {
		return nil, err
	}
	query = d.Rebind(query)
	var result []schema.Media
	if err := d.Select(&result, query, args...); err != nil {
		return nil, err
	}
	return result, nil
}
