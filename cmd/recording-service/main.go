package main

import (
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog/log"
	internalconfig "gitlab.com/heex/backend/golang-boilerplate/internal/config"
	"gitlab.com/heex/backend/golang-boilerplate/internal/infrastructure/db/nosql"
	grpcserver "gitlab.com/heex/backend/golang-boilerplate/internal/interfaces/grpc"
	"gitlab.com/heex/backend/golang-boilerplate/internal/services"
	eventservice "gitlab.com/heex/backend/protobuf-generated/go/event-service"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"time"
)

func main() {
	log.Info().Msg("Starting recording-service ..")
	ctx, cancelFunc := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancelFunc()

	cfg := internalconfig.New()

	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.AWS.BucketRegion),
		config.WithCredentialsProvider(
			aws.NewCredentialsCache(
				credentials.NewStaticCredentialsProvider(cfg.AWS.AccessKey, cfg.AWS.SecretKey, ""),
			),
		),
	)
	if err != nil {
		panic(err)
	}
	client := s3.NewFromConfig(awsCfg)
	s3Service := services.NewS3Service(client, cfg.AWS.Bucket)

	mongoDB, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.Mongo.URI))
	if err != nil {
		panic(err)
	}
	mongoConn := mongoDB.Database(cfg.Mongo.Name)

	conn, err := grpc.NewClient(cfg.EventServiceURI, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	eventServiceClient := eventservice.NewEventServiceClient(conn)
	eventService := services.NewEventService(
		services.EventServiceWithEventServiceClient(eventServiceClient),
	)
	recordingRepo := nosql.NewRecordingRepository(mongoConn)
	recordingService := services.NewRecordingApp(
		services.RecordingServiceWithS3Service(s3Service),
		services.RecordingServiceWithMongoClient(mongoDB),
		services.RecordingServiceWithRecordingRepo(recordingRepo),
		services.RecordingServiceWithEventService(eventService),
	)

	s, err := grpcserver.NewServer(grpcserver.NewServerWithRecordingService(recordingService))
	if err != nil {
		panic(err)
	}
	log.Info().Msg(fmt.Sprintf("recording-service started on port: %d", cfg.Server.Port))
	s.Start(cfg.Server.Port)
}
