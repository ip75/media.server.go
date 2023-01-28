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

	category := db.FindCategory(uint32(c.CategoryID.Int32)).ToStream()
	scripture := db.FindScripture(uint32(c.ScriptureID.Int32)).ToStream()
	location := db.FindLocation(uint32(c.LocationID.Int32)).ToStream()

	streamCollection := &pb.Collection{
		ID:           uint64(c.ID),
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

func (db *Database) MediaToStream(m *schema.Media) (*pb.MediaItem, error) {

	location := db.FindLocation(uint32(m.LocationID.Int32)).ToStream()
	category := db.FindCategory(uint32(m.CategoryID.Int32)).ToStream()

	mediaTags, err := db.GetMediaTags(uint64(m.ID))
	if err != nil {
		return nil, err
	}
	mediaAttributes, err := db.GetMediaAttributes(uint64(m.ID))
	if err != nil {
		return nil, err
	}
	mediaScriptures, err := db.GetMediaScriptures(uint64(m.ID))
	if err != nil {
		return nil, err
	}

	return &pb.MediaItem{
		ID:             uint64(m.ID),
		Type:           pb.MediaType(pb.MediaType_value[m.Type]),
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
		Size:           m.Size.Int64,
		Language:       pb.Language(pb.Language_value[m.Language]),
		Cover:          tools.Base64Picture(m.CoverUrl.String),
		Transcript: &pb.Transcript{
			Html: m.Text.String,
		},
		Scriptures: mediaScriptures,
		Attributes: mediaAttributes,
		Tags:       mediaTags,

		Duration: durationpb.New(2 * time.Hour), // TODO: convert m.Duration to time.Duration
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
			ID:    uint64(v.ID),
			Type:  pb.MediaAttributeType(pb.MediaAttributeType_value[v.Type]),
			Value: v.Value,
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
			Id:          uint64(v.ID),
			Name:        v.Name,
			Description: v.Description.String,
			Canto:       v.Canto.Int32,
			Chapter:     v.Chapter.Int32,
			Verse:       v.Verse.Int32,
		})
	}

	return result, nil
}
