package cmd

import (
	"net"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	pb "gitlab.com/bvgm/media-server/api/proto"
	"gitlab.com/bvgm/media-server/internal/env"
	"gitlab.com/bvgm/media-server/internal/database"
	"gitlab.com/bvgm/media-server/internal/services"
	"google.golang.org/grpc"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the server",
	Long: `Start the server with gRPC interface to accept clients requests.
        For example:

        server serve`,
	Run: func(cmd *cobra.Command, args []string) {
		log.Print("Start goswami.ru server...")
		launchServer()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.PersistentFlags().String("background", "", "Run service in daemon mode")

	// Here you will define your flags and configuration settings.
	log.SetFormatter(&log.TextFormatter{
		DisableColors: false,
		FullTimestamp: true,
		ForceColors:   true,
	})

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func launchServer() {

	// get configuration from config file
	config := env.GetConfig()
	listener, err := net.Listen("tcp", config.General.Listen)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
		return
	}

	// initialize database connection
	var database database.Database
	if err = database.Connect(config.PostgreSQL.DSN); err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
		return
	}

	var opts []grpc.ServerOption
	grpcServer := grpc.NewServer(opts...)
	pb.RegisterMediaServiceServer(grpcServer, services.NewMediaServer(&database))
	pb.RegisterUserServiceServer(grpcServer, services.NewUserServer(&database))

	go func() {
		if err = grpcServer.Serve(listener); err != nil {
			log.Fatalf("gRPC server is stoped: %v", err)
			return
		}
	}()

	if err = services.NewMediaStreamer(&database, config).Serve(); err != nil {
		log.Fatalf("Media streaming failed: %v", err)
		return
	}
}

