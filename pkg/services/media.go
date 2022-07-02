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

	// use http.ServFile to return stream to user application
	// https://golang.hotexamples.com/examples/http/-/ServeFile/golang-servefile-function-examples.html
	return nil
}

func (m mediaServer) GetCollectionMedia(collectionID *pb.ID, stream pb.MediaService_GetCollectionMediaServer) error {
	log.Info("Get media list of specified collection")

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
