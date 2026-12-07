package schema

import (
	"database/sql"

	pb "gitlab.com/bvgm/media-server/api/proto"
)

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

func (t *Tag) ToStream() *pb.Tag {
	if t == nil {
		return nil
	}

	return &pb.Tag{
		ID:   uint64(t.ID),
		Name: t.Name,
	}
}

func (l *Location) ToStream() *pb.Location {
	if l == nil {
		return nil
	}

	return &pb.Location{
		Id:   uint64(l.ID),
		Name: l.Name,
	}
}

func (c *Category) ToStream() *pb.Category {
	if c == nil {
		return nil
	}

	return &pb.Category{
		Id:   uint64(c.ID),
		Name: c.Name,
	}
}

func (s *Scripture) ToStream() *pb.Scripture {
	if s == nil {
		return nil
	}

	return &pb.Scripture{
		Id:          uint64(s.ID),
		Name:        s.Name,
		Description: s.Description.String,
		Expression:  s.Expression.String,
	}
}

