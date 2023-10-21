package services

import (
	log "github.com/sirupsen/logrus"
	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/pkg/database"
)

type mediaServer struct {
	pb.UnimplementedMediaServiceServer
	mediaDatabase *database.Database
}

func NewMediaServer(db *database.Database) *mediaServer {

	return &mediaServer{mediaDatabase: db}
}

func (m mediaServer) GetMediaListByFilter(filter *pb.MediaFilter, stream pb.MediaService_GetMediaListByFilterServer) error {
	log.Info("Get media list by filter")

	mediaList, err := m.mediaDatabase.GetFilteredMediaItems(filter)
	if err != nil {
		log.Error("Get media list by filter: ", err)
		return err
	}

	for _, media := range mediaList {

		item, err := m.mediaDatabase.MediaToStream(&media)
		if err != nil {
			log.Error("Error occured when converting media to stream: ", err)
			return err
		}

		err = stream.Send(item)
		if err != nil {
			log.Error("Send stream item failed: ", err)
			return err
		}
	}
	return nil
}

func (m mediaServer) GetCollectionMedia(collectionID *pb.ID, stream pb.MediaService_GetCollectionMediaServer) error {
	log.Info("Get media list of specified collection")

	mediaList, err := m.mediaDatabase.GetCollectionMediaItems(collectionID.ID)
	if err != nil {
		log.Error("Get media list by collection ID: ", err)
		return err
	}

	log.Info(len(mediaList), " media items retrieved from database")

	for _, media := range mediaList {

		item, err := m.mediaDatabase.MediaToStream(&media)
		if err != nil {
			log.Error("Error occured when converting media to stream: ", err)
			return err
		}

		err = stream.Send(item)
		if err != nil {
			log.Error("Send stream item failed: ", err)
			return err
		}
	}

	return nil
}

func (m mediaServer) GetCollections(collectionID *pb.ID, stream pb.MediaService_GetCollectionsServer) error {
	log.Info("Get collection list by ID: ", collectionID.ID)

	collections, err := m.mediaDatabase.GetCollections(collectionID.ID)
	if err != nil {
		log.Error("Get collection list by ID: ", err)
		return err
	}

	for _, collection := range collections {

		item, err := m.mediaDatabase.CollectionToStream(&collection)
		if err != nil {
			log.Error("Convert collection failed: ", err)
			return err
		}

		err = stream.Send(item)
		if err != nil {
			log.Error("Send stream item failed: ", err)
			return err
		}
	}
	return nil
}

func (m mediaServer) mustEmbedUnimplementedMediaServiceServer() {

}
