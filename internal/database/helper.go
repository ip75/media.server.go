package database

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type pgInterval struct {
	pgtype.Interval
}

func NewPgInterval(i pgtype.Interval) pgInterval {
	return pgInterval{Interval: i}
}

func (i pgInterval) Duration() time.Duration {
	return time.Microsecond*time.Duration(i.Microseconds) + time.Duration(i.Days*24)*time.Hour + time.Duration(i.Months*31*24)*time.Hour
}

