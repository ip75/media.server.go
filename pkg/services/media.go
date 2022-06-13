package services

import (
	pb "github.com/ip75/goswami.ru/api/proto"
	"github.com/ip75/goswami.ru/pkg/database"
	log "github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/wrapperspb"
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
	return nil
}

func (m mediaServer) GetCollectionMedia(collectionID *wrapperspb.UInt64Value, stream pb.MediaService_GetCollectionMediaServer) error {
	log.Info("Get media list of specified collection")
	return nil
}

func (m mediaServer) GetCollections(collectionID *wrapperspb.UInt64Value, stream pb.MediaService_GetCollectionsServer) error {
	log.Info("Get collection list by ID: ", collectionID.Value)

	collections, err := m.mediaDatabase.GetCollections(collectionID.Value)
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
