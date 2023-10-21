package database

import (
	"time"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/pkg/database/schema"
	"gitlab.com/bvgm/media-server/pkg/tools"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (db *Database) CollectionToStream(c *schema.Collection) (*pb.Collection, error) {

	category := db.FindCategory(c.CategoryID.Uint32).ToStream()
	scripture := db.FindScripture(c.ScriptureID.Uint32).ToStream()
	location := db.FindLocation(c.LocationID.Uint32).ToStream()

	streamCollection := &pb.Collection{
		ID:           uint64(c.ID.Uint32),
		ShortName:    c.ShortName.String,
		FullName:     c.FullName.String,
		Annotation:   c.Annotation.String,
		Source:       pb.CollectionSource(pb.CollectionSource_value[c.Source.String]),
		ImageBase64:  tools.Base64Picture(c.ImageUrl.String),
		Category:     category,
		Scripture:    scripture,
		Canto:        c.Canto.Uint32,
		Chapter:      c.Chapter.Uint32,
		Verse:        c.Verse.Uint32,
		DateFrom:     timestamppb.New(time.UnixMicro(c.DateFrom.Microseconds)),
		DateTo:       timestamppb.New(time.UnixMicro(c.DateTo.Microseconds)),
		Language:     pb.Language(pb.Language_value[c.Language.String]),
		New:          c.New.Bool,
		Visible:      c.Visible.Bool,
		Location:     location,
		IsShowDetail: c.ShowDetail.Bool,
		Orderby:      pb.OrderBy(pb.OrderBy_value[c.OrderBy.String]),
		Direction:    pb.Direction(pb.Direction_value[c.Direction.String]),
		OrderNumber:  c.OrderNumber.Uint32,
	}

	return streamCollection, nil
}

func (db *Database) MediaToStream(m *schema.Media) (*pb.MediaItem, error) {
	location := db.FindLocation(m.LocationID.Uint32).ToStream()
	category := db.FindCategory(m.CategoryID.Uint32).ToStream()

	mediaTags, err := db.GetMediaTags(uint64(m.ID.Uint32))
	if err != nil {
		return nil, err
	}
	mediaAttributes, err := db.GetMediaAttributes(uint64(m.ID.Uint32))
	if err != nil {
		return nil, err
	}
	mediaScriptures, err := db.GetMediaScriptures(uint64(m.ID.Uint32))
	if err != nil {
		return nil, err
	}
	return &pb.MediaItem{
		ID:             uint64(m.ID.Uint32),
		Type:           pb.MediaType(pb.MediaType_value[m.Type.String]),
		Title:          m.Title.String,
		Teaser:         m.Teaser.String,
		JiraRef:        m.JiraRef.String,
		Description:    m.Text.String,
		OccurrenceDate: timestamppb.New(m.OccurrenceDate.Time),
		IssueDate:      timestamppb.New(m.IssueDate.Time),
		Category:       category,
		ImageBase64:    tools.Base64Picture(m.ImageUrl.String),
		FileUrl:        m.FileUrl.String,
		AliasUrl:       m.AliasUrl.String,
		Location:       location,
		Visible:        m.Visible.Bool,
		Size:           int64(m.Size.Uint32),
		Language:       pb.Language(pb.Language_value[m.Language.String]),
		Cover:          tools.Base64Picture(m.CoverUrl.String),
		Transcript: &pb.Transcript{
			Html: m.Text.String,
		},
		Scriptures: mediaScriptures,
		Attributes: mediaAttributes,
		Tags:       mediaTags,

		Duration: durationpb.New(NewPgInterval(m.Duration).Duration()),
	}, nil
}

func (db *Database) GetMediaTags(mediaID uint64) ([]*pb.Tag, error) {
	tags := []schema.Tag{}

	err := db.Select(&tags, queryMediaTags, mediaID)
	if err != nil {
		return nil, err
	}

	var result []*pb.Tag

	for _, v := range tags {
		result = append(result, &pb.Tag{
			ID:   uint64(v.ID),
			Name: v.Name,
		})
	}

	return result, nil
}

func (db *Database) GetMediaAttributes(mediaID uint64) ([]*pb.MediaAttribute, error) {
	attributes := []schema.MediaAttribute{}

	err := db.Select(&attributes, queryMediaAttributes, mediaID)
	if err != nil {
		return nil, err
	}

	var result []*pb.MediaAttribute

	for _, v := range attributes {
		result = append(result, &pb.MediaAttribute{
			ID:    uint64(v.ID.Uint32),
			Type:  pb.MediaAttributeType(pb.MediaAttributeType_value[v.Type.String]),
			Value: v.Value.String,
		})
	}

	return result, nil
}

func (db *Database) GetMediaScriptures(mediaID uint64) ([]*pb.MediaScripture, error) {

	scriptures := []schema.MediaScripture{}

	err := db.Select(&scriptures, queryMediaScriptures, mediaID)
	if err != nil {
		return nil, err
	}

	var result []*pb.MediaScripture
	for _, v := range scriptures {
		result = append(result, &pb.MediaScripture{
			Id:          uint64(v.ID.Uint32),
			Name:        v.Name.String,
			Description: v.Description.String,
			Canto:       v.Canto.Int32,
			Chapter:     v.Chapter.Int32,
			Verse:       v.Verse.Int32,
		})
	}

	return result, nil
}
