package services

import (
	"context"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/env"
)

type configServer struct {
	pb.UnimplementedConfigServiceServer
	config *env.Config
}

func NewConfigServer(config *env.Config) *configServer {
	return &configServer{config: config}
}

func (s *configServer) GetConfig(context.Context, *pb.GetConfigRequest) (*pb.GetConfigResponse, error) {
	return &pb.GetConfigResponse{
		ServerVersion:      s.config.General.Version,
		AudioStreamBaseUrl: s.config.General.AudioStreamBaseURL,
	}, nil
}
