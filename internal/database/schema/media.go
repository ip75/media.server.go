package schema

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type Collection struct {
	ID          pgtype.Uint32 `db:"id"`
	ShortName   pgtype.Text   `db:"short_name"`
	FullName    pgtype.Text   `db:"full_name"`
	Annotation  pgtype.Text   `db:"annotation"`
	Source      pgtype.Text   `db:"source"`
	ImageUrl    pgtype.Text   `db:"img_url"`
	CategoryID  pgtype.Uint32 `db:"category_id"`
	ScriptureID pgtype.Uint32 `db:"scripture_id"`
	Canto       pgtype.Uint32 `db:"canto"`
	Chapter     pgtype.Uint32 `db:"chapter"`
	Verse       pgtype.Uint32 `db:"verse"`
	DateFrom    pgtype.Time   `db:"date_from"`
	DateTo      pgtype.Time   `db:"date_to"`
	Language    pgtype.Text   `db:"language"`
	OrderBy     pgtype.Text   `db:"order_by"`
	Direction   pgtype.Text   `db:"direction"`
	New         pgtype.Bool   `db:"is_new"`
	Visible     pgtype.Bool   `db:"visible"`
	LocationID  pgtype.Uint32 `db:"location_id"`
	OrderNumber pgtype.Uint32 `db:"ordern"`
	ShowDetail  pgtype.Bool   `db:"is_show_detail"`
	SubName     pgtype.Text   `db:"sub_name"`
}

type Media struct {
	ID             pgtype.Uint32    `db:"id"`
	Type           pgtype.Text      `db:"type"`
	Title          pgtype.Text      `db:"title"`
	Teaser         pgtype.Text      `db:"teaser"`
	JiraRef        pgtype.Text      `db:"jira_ref"`
	Text           pgtype.Text      `db:"text"`
	TextAI         pgtype.Text      `db:"text_ai"`
	TextClaude     pgtype.Text      `db:"text_claude"`
	OccurrenceDate pgtype.Date      `db:"occurrence_date"`
	IssueDate      pgtype.Timestamp `db:"issue_date"`
	CategoryID     pgtype.Uint32    `db:"category_id"`
	ImageUrl       pgtype.Text      `db:"img_url"`
	CoverUrl       pgtype.Text      `db:"cover_url"`
	FileUrl        pgtype.Text      `db:"file_url"`
	AliasUrl       pgtype.Text      `db:"alias_url"`
	LocationID     pgtype.Uint32    `db:"location_id"`
	Visible        pgtype.Bool      `db:"visible"`
	Duration       pgtype.Interval  `db:"duration"`
	Size           pgtype.Uint32    `db:"size"`
	Language       pgtype.Text      `db:"language"`
}

type MediaAttribute struct {
	ID    pgtype.Uint32 `db:"id"`
	Type  pgtype.Text   `db:"data_type"`
	Value pgtype.Text   `db:"value"`
}

type MediaScripture struct {
	ID          pgtype.Uint32 `db:"id"`
	Name        pgtype.Text   `db:"name"`
	Description pgtype.Text   `db:"description"`
	Canto       pgtype.Int4   `db:"canto"`
	Chapter     pgtype.Int4   `db:"chapter"`
	Verse       pgtype.Int4   `db:"verse"`
}

type FilteredMedia struct {
	Media
	ScriptureID pgtype.Int4 `db:"scripture_id"`
	Canto       pgtype.Int4 `db:"canto"`
	Chapter     pgtype.Int4 `db:"chapter"`
	Verse       pgtype.Int4 `db:"verse"`
}

