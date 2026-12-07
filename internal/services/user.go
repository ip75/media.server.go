package services

import (
	"context"

	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal"
	"gitlab.com/bvgm/media-server/internal/database"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type userServer struct {
	pb.UnimplementedUserServiceServer
	database *database.Database
}

func NewUserServer(db *database.Database) *userServer {
	return &userServer{database: db}
}

func (a *userServer) LogIn(context.Context, *pb.Credentials) (*pb.Token, error) {
	return nil, nil
}

func (a *userServer) RegisterUser(context.Context, *pb.User) (*pb.User, error) {
	return nil, nil
}

func (a *userServer) AddMediaToHistory(context.Context, *pb.ID) (*wrapperspb.BoolValue, error) {
	return nil, pkg.ErrNotImplementedYet
}
func (a *userServer) GetUserHistory(*pb.Token, pb.UserService_GetUserHistoryServer) error {
	return pkg.ErrNotImplementedYet
}
func (a *userServer) DeleteUser(context.Context, *pb.User) (*wrapperspb.BoolValue, error) {
	return nil, pkg.ErrNotImplementedYet
}

func (a *userServer) mustEmbedUnimplementedAuthServiceServer() {

}

