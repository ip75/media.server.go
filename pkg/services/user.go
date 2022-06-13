package services

import (
	"context"

	pb "github.com/ip75/goswami.ru/api/proto"
	"github.com/ip75/goswami.ru/pkg"
	"github.com/ip75/goswami.ru/pkg/database"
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

func (a *userServer) AddMediaToHistory(context.Context, *wrapperspb.UInt64Value) (*wrapperspb.BoolValue, error) {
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
