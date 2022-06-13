package schema

import "database/sql"

type Scripture struct {
	ID          uint32         `db:"id"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	Expression  sql.NullString `db:"expression"`
}

type Tag struct {
	ID   uint32 `db:"id"`
	Name string `db:"name"`
}

type Location struct {
	ID   uint32 `db:"id"`
	Name string `db:"name"`
}

type Category struct {
	ID   uint32 `db:"id"`
	Name string `db:"name"`
}
