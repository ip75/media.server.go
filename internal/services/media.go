package services

import (
	"context"
	"log/slog"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/database"
	"gitlab.com/bvgm/media-server/internal/database/schema"
	"gitlab.com/bvgm/media-server/internal/semantic"
)

type mediaServer struct {
	pb.UnimplementedMediaServiceServer
	mediaDatabase  *database.Database
	semanticClient *semantic.Client
}

func NewMediaServer(db *database.Database, semanticClient *semantic.Client) *mediaServer {
	return &mediaServer{mediaDatabase: db, semanticClient: semanticClient}
}

func (m mediaServer) GetMediaListByFilter(filter *pb.MediaFilter, stream pb.MediaService_GetMediaListByFilterServer) error {
	slog.Info("get media list by filter", "filter", filter)

	mediaList, scores, err := m.getFilteredMedia(filter)
	if err != nil {
		slog.Error("get media list by filter", "error", err)
		return err
	}

	ids := make([]uint64, 0, len(mediaList))
	for _, media := range mediaList {
		ids = append(ids, uint64(media.ID.Uint32))
	}

	tagsBatch, err := m.mediaDatabase.GetMediaTagsBatch(ids)
	if err != nil {
		slog.Error("get media tags batch", "error", err)
		return err
	}
	attributesBatch, err := m.mediaDatabase.GetMediaAttributesBatch(ids)
	if err != nil {
		slog.Error("get media attributes batch", "error", err)
		return err
	}
	scripturesBatch, err := m.mediaDatabase.GetMediaScripturesBatch(ids)
	if err != nil {
		slog.Error("get media scriptures batch", "error", err)
		return err
	}

	for _, media := range mediaList {
		id := uint64(media.ID.Uint32)

		item, err := m.mediaDatabase.MediaToStream(&media,
			tagsBatch[id], attributesBatch[id], scripturesBatch[id],
		)
		if err != nil {
			slog.Error("convert media to stream", "error", err)
			return err
		}
		if s, ok := scores[id]; ok {
			item.SemanticScore = s.Score
			item.MatchStartSec = s.StartSec
			item.MatchEndSec = s.EndSec
		}

		err = stream.Send(item)
		if err != nil {
			slog.Error("send stream item failed", "error", err)
			return err
		}
	}

	slog.Info("media list sent", "count", len(mediaList))

	return nil
}

type semanticMatch struct {
	Score    float32
	StartSec uint32
	EndSec   uint32
}

func (m mediaServer) getFilteredMedia(filter *pb.MediaFilter) ([]schema.Media, map[uint64]semanticMatch, error) {
	if filter.SemanticQuery == "" || m.semanticClient == nil || !m.semanticClient.Enabled() {
		mediaList, err := m.mediaDatabase.GetFilteredMediaItems(filter)
		return mediaList, nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), m.semanticClient.SearchTimeout())
	defer cancel()

	limit := filter.PageSize
	if limit == 0 {
		limit = 20
	}
	offset := filter.PageNumber * limit
	want := offset + limit
	// Over-fetch chunks, then dedupe to unique media for requested page.
	qLimit := want * 10
	hits, err := m.semanticClient.SearchText(ctx, filter.SemanticQuery, qLimit)
	if err != nil {
		return nil, nil, err
	}
	if len(hits) == 0 {
		return []schema.Media{}, map[uint64]semanticMatch{}, nil
	}

	ids := make([]uint64, 0, want)
	scores := make(map[uint64]semanticMatch, want)
	seen := map[uint64]bool{}
	for _, hit := range hits {
		if seen[hit.MediaID] {
			continue
		}
		seen[hit.MediaID] = true
		ids = append(ids, hit.MediaID)
		scores[hit.MediaID] = semanticMatch{Score: hit.Score, StartSec: hit.StartSec, EndSec: hit.EndSec}
		if uint32(len(ids)) >= want {
			break
		}
	}
	if offset >= uint32(len(ids)) {
		return []schema.Media{}, map[uint64]semanticMatch{}, nil
	}
	ids = ids[offset:]

	items, err := m.mediaDatabase.GetMediaItemsByIDs(ids)
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[uint64]schema.Media, len(items))
	for _, item := range items {
		byID[uint64(item.ID.Uint32)] = item
	}
	ordered := make([]schema.Media, 0, len(ids))
	for _, id := range ids {
		if item, ok := byID[id]; ok {
			ordered = append(ordered, item)
		}
	}
	return ordered, scores, nil
}

func (m mediaServer) GetCollectionMedia(collectionID *pb.ID, stream pb.MediaService_GetCollectionMediaServer) error {
	slog.Info("get media list of specified collection")

	mediaList, err := m.mediaDatabase.GetCollectionMediaItems(collectionID.ID)
	if err != nil {
		slog.Error("get media list by collection id", "error", err)
		return err
	}

	slog.Info("media items retrieved", "count", len(mediaList))

	ids := make([]uint64, 0, len(mediaList))
	for _, media := range mediaList {
		ids = append(ids, uint64(media.ID.Uint32))
	}

	tagsBatch, err := m.mediaDatabase.GetMediaTagsBatch(ids)
	if err != nil {
		slog.Error("get media tags batch", "error", err)
		return err
	}
	attributesBatch, err := m.mediaDatabase.GetMediaAttributesBatch(ids)
	if err != nil {
		slog.Error("get media attributes batch", "error", err)
		return err
	}
	scripturesBatch, err := m.mediaDatabase.GetMediaScripturesBatch(ids)
	if err != nil {
		slog.Error("get media scriptures batch", "error", err)
		return err
	}

	for _, media := range mediaList {
		id := uint64(media.ID.Uint32)

		item, err := m.mediaDatabase.MediaToStream(&media,
			tagsBatch[id], attributesBatch[id], scripturesBatch[id],
		)
		if err != nil {
			slog.Error("convert media to stream", "error", err)
			return err
		}

		err = stream.Send(item)
		if err != nil {
			slog.Error("send stream item failed", "error", err)
			return err
		}
	}

	return nil
}

func (m mediaServer) GetCollections(collectionID *pb.ID, stream pb.MediaService_GetCollectionsServer) error {
	slog.Info("get collection list by id", "collection_id", collectionID.ID)

	collections, err := m.mediaDatabase.GetCollections(collectionID.ID)
	if err != nil {
		slog.Error("get collection list by id", "error", err)
		return err
	}

	for _, collection := range collections {

		item, err := m.mediaDatabase.CollectionToStream(&collection)
		if err != nil {
			slog.Error("convert collection failed", "error", err)
			return err
		}

		err = stream.Send(item)
		if err != nil {
			slog.Error("send stream item failed", "error", err)
			return err
		}
	}
	return nil
}

func (m mediaServer) GetTags(filter *pb.TagFilter, stream pb.MediaService_GetTagsServer) error {
	slog.Info("get tags", "filter", filter)

	tags, err := m.mediaDatabase.GetTags(filter.Tokens, filter.PageNumber, filter.PageSize)
	if err != nil {
		slog.Error("get tags failed", "error", err)
		return err
	}

	for _, t := range tags {
		if err := stream.Send(t.ToStream()); err != nil {
			slog.Error("send tag failed", "error", err)
			return err
		}
	}

	slog.Info("tags sent", "count", len(tags))
	return nil
}

func (m mediaServer) mustEmbedUnimplementedMediaServiceServer() {

}
