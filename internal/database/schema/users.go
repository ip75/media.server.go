package schema

import (
	"database/sql"
	"time"
)

type User struct {
	ID              uint32    `db:"id"`
	Username        string    `db:"username"`
	Email           string    `db:"email"`
	Password        string    `db:"password"`
	IsActive        bool      `db:"is_active"`
	BirthDate       time.Time `db:"birth_date"`
	City            string    `db:"city"`
	EmailSubscriber bool      `db:"email_subscriber"`
	ImageUrl        string    `db:"img_url"`
}

type Role struct {
	ID          uint32         `db:"id"`
	Name        sql.NullString `db:"name"`
	Code        sql.NullString `db:"code"`
	Description sql.NullString `db:"description"`
}

