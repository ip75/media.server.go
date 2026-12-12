package services

import (
	"log/slog"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/database"
)

type mediaServer struct {
	pb.UnimplementedMediaServiceServer
	mediaDatabase *database.Database
}

func NewMediaServer(db *database.Database) *mediaServer {

	return &mediaServer{mediaDatabase: db}
}

func (m mediaServer) GetMediaListByFilter(filter *pb.MediaFilter, stream pb.MediaService_GetMediaListByFilterServer) error {
	slog.Info("get media list by filter", "filter", filter)

	mediaList, err := m.mediaDatabase.GetFilteredMediaItems(filter)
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

		err = stream.Send(item)
		if err != nil {
			slog.Error("send stream item failed", "error", err)
			return err
		}
	}

	slog.Info("media list sent", "count", len(mediaList))

	return nil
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
