package grpc

import (
	"fmt"
	"github.com/rs/zerolog/log"
	"gitlab.com/heex/backend/golang-boilerplate/internal/services"
	recordingsservice "gitlab.com/heex/backend/protobuf-generated/go/recording-service"
	"google.golang.org/grpc"
	"net"
)

type ServerConfiguration func(s *Server) error

type Server struct {
	recordingService services.Recording
	recordingsservice.UnimplementedRecordingServiceServer
}

func NewServer(cfgs ...ServerConfiguration) (*Server, error) {
	s := &Server{}

	for _, cfg := range cfgs {
		err := cfg(s)
		if err != nil {
			return nil, err
		}
	}

	return s, nil
}

func NewServerWithRecordingService(rs services.Recording) ServerConfiguration {
	return func(s *Server) error {
		s.recordingService = rs
		return nil
	}
}

func (s *Server) Start(port int) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Err(err).Msg("error while starting server")
	}

	grpcServer := grpc.NewServer()
	recordingsservice.RegisterRecordingServiceServer(grpcServer, s)

	if err := grpcServer.Serve(lis); err != nil {
		log.Err(err).Msg("failed to serve")
	}
}
