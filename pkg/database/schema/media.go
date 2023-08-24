package schema

import (
	"database/sql"
)

type Collection struct {
	ID          int32          `db:"id"`
	ShortName   sql.NullString `db:"short_name"`
	FullName    sql.NullString `db:"full_name"`
	Annotation  sql.NullString `db:"annotation"`
	Source      string         `db:"source"`
	ImageUrl    sql.NullString `db:"img_url"`
	CategoryID  sql.NullInt32  `db:"category_id"`
	ScriptureID sql.NullInt32  `db:"scripture_id"`
	Canto       sql.NullInt32  `db:"canto"`
	Chapter     sql.NullInt32  `db:"chapter"`
	Verse       sql.NullInt32  `db:"verse"`
	DateFrom    sql.NullTime   `db:"date_from"`
	DateTo      sql.NullTime   `db:"date_to"`
	Language    sql.NullString `db:"language"`
	OrderBy     sql.NullString `db:"order_by"`
	Direction   sql.NullString `db:"direction"`
	New         sql.NullBool   `db:"is_new"`
	Visible     sql.NullBool   `db:"visible"`
	LocationID  sql.NullInt32  `db:"location_id"`
	OrderNumber sql.NullInt32  `db:"ordern"`
	ShowDetail  sql.NullBool   `db:"is_show_detail"`
}

type Media struct {
	ID             int32          `db:"id"`
	Type           string         `db:"type"`
	Title          sql.NullString `db:"title"`
	Teaser         sql.NullString `db:"teaser"`
	JiraRef        sql.NullString `db:"jira_ref"`
	Text           sql.NullString `db:"text"`
	OccurrenceDate sql.NullTime   `db:"occurrence_date"`
	IssueDate      sql.NullTime   `db:"issue_date"`
	CategoryID     sql.NullInt32  `db:"category_id"`
	ImageUrl       sql.NullString `db:"img_url"`
	CoverUrl       sql.NullString `db:"cover_url"`
	FileUrl        sql.NullString `db:"file_url"`
	AliasUrl       sql.NullString `db:"alias_url"`
	LocationID     sql.NullInt32  `db:"location_id"`
	Visible        sql.NullBool   `db:"visible"`
	Duration       sql.NullString `db:"duration"` // will be pq.interval soon https://github.com/lib/pq/issues/78
	Size           sql.NullInt64  `db:"size"`
	Language       string         `db:"language"`
}

type MediaAttribute struct {
	ID    uint32 `db:"id"`
	Type  string `db:"data_type"`
	Value string `db:"value"`
}

type MediaScripture struct {
	ID          uint32         `db:"id"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	Canto       sql.NullInt32  `db:"canto"`
	Chapter     sql.NullInt32  `db:"chapter"`
	Verse       sql.NullInt32  `db:"verse"`
}

type FilteredMedia struct {
	Media
	ScriptureID sql.NullInt32 `db:"scripture_id"`
	Canto       sql.NullInt32 `db:"canto"`
	Chapter     sql.NullInt32 `db:"chapter"`
	Verse       sql.NullInt32 `db:"verse"`
}
