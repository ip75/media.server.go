package database

import (
	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/pkg/database/schema"
	"gitlab.com/bvgm/media-server/pkg/tools"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (db *Database) CollectionToStream(c *schema.Collection) (*pb.Collection, error) {

	category := db.FindCategory(uint32(c.CategoryID.Int32)).ToStream()
	scripture := db.FindScripture(uint32(c.ScriptureID.Int32)).ToStream()
	location := db.FindLocation(uint32(c.LocationID.Int32)).ToStream()

	streamCollection := &pb.Collection{
		ID:           uint64(c.ID.Int32),
		ShortName:    c.ShortName.String,
		FullName:     c.FullName.String,
		Annotation:   c.Annotation.String,
		Source:       pb.CollectionSource(pb.CollectionSource_value[c.Source]),
		ImageBase64:  tools.Base64Picture(c.ImageUrl.String),
		Category:     category,
		Scripture:    scripture,
		Canto:        uint32(c.Canto.Int32),
		Chapter:      uint32(c.Chapter.Int32),
		Verse:        uint32(c.Verse.Int32),
		DateFrom:     timestamppb.New(c.DateFrom.Time),
		DateTo:       timestamppb.New(c.DateTo.Time),
		Language:     pb.Language(pb.Language_value[c.Language.String]),
		New:          c.New.Bool,
		Visible:      c.Visible.Bool,
		Location:     location,
		IsShowDetail: c.ShowDetail.Bool,
		Orderby:      pb.OrderBy(pb.OrderBy_value[c.OrderBy.String]),
		Direction:    pb.Direction(pb.Direction_value[c.Direction.String]),
		OrderNumber:  uint32(c.OrderNumber.Int32),
	}

	return streamCollection, nil

}
