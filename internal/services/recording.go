package services

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/aggregate"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/enums"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/valueobject"
	"gitlab.com/heex/backend/golang-boilerplate/internal/infrastructure/db/nosql"
	"gitlab.com/heex/backend/golang-boilerplate/pkg/tools"
	"gitlab.com/heex/backend/protobuf-generated/go/commons"
	eventservice "gitlab.com/heex/backend/protobuf-generated/go/event-service"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type RecordingConfiguration func(u *RecordingImpl) error

type Recording interface {
	GetRecording(ctx context.Context, workspaceID, UUID string) (*aggregate.Recording, error)
	ListRecordings(ctx context.Context, sort []valueobject.Sort, filters []valueobject.Filter, workspaceID string, page, limit int64) ([]*aggregate.Recording, int64, error)
	CountRecordings(ctx context.Context, filters []valueobject.Filter, workspaceID string) (int64, int64, error)
	UploadRecording(ctx context.Context, bytes []byte, eventID, workspaceID string) error
	DeleteRecording(ctx context.Context, workspaceID, UUID string) error
}

var recordingFiltersMap = map[string]string{
	"id":             "uuid",
	"created_at":     "metadata.created_at",
	"updated_at":     "metadata.updated_at",
	"event_id":       "event_id",
	"type":           "type",
	"size":           "size",
	"file_extension": "file_extension",
	"location":       "location",
}

var (
	ErrUnknown            = errors.New("unknown error")
	ErrRecordingNotfound  = errors.New("recording not found")
	ErrCannotUploadFile   = errors.New("cannot upload file")
	ErrMissingWorkspaceID = errors.New("workspace ID is missing")
)
var extensionsToType = map[string]enums.FileType{
	".jpg":  enums.Image,
	".mp4":  enums.Video,
	".png":  enums.Image,
	".jpeg": enums.Image,
	".mcap": enums.Mcap,
	".db3":  enums.Ros,
	".bag":  enums.Ros2,
	".txt":  enums.Txt,
	".fls":  enums.PointCloud,
	".pcd":  enums.PointCloud,
	".las":  enums.PointCloud,
}

const ()

type RecordingImpl struct {
	recordingRepository nosql.Recording
	s3Service           S3
	eventService        EventService
	mongoClient         *mongo.Client // For transaction purpose
}

func NewRecordingApp(cfgs ...RecordingConfiguration) *RecordingImpl {
	r := new(RecordingImpl)

	for _, cfg := range cfgs {
		err := cfg(r)
		if err != nil {
			panic(err)
		}
	}

	return r
}

func RecordingServiceWithRecordingRepo(rr nosql.Recording) RecordingConfiguration {
	return func(r *RecordingImpl) error {
		r.recordingRepository = rr
		return nil
	}
}

func RecordingServiceWithS3Service(s3 S3) RecordingConfiguration {
	return func(r *RecordingImpl) error {
		r.s3Service = s3
		return nil
	}
}

func RecordingServiceWithMongoClient(cl *mongo.Client) RecordingConfiguration {
	return func(r *RecordingImpl) error {
		r.mongoClient = cl
		return nil
	}
}

func RecordingServiceWithEventService(es EventService) RecordingConfiguration {
	return func(r *RecordingImpl) error {
		r.eventService = es
		return nil
	}
}

func (r RecordingImpl) GetRecording(ctx context.Context, workspaceID, UUID string) (*aggregate.Recording, error) {
	recording, err := r.recordingRepository.Get(ctx, bson.D{{Key: "metadata.workspace_id", Value: workspaceID}}, UUID)
	if err != nil {
		return nil, ErrRecordingNotfound
	}

	tmpLocation, err := r.s3Service.GetWithPreSigned(ctx, string(recording.GetLocation()))
	if err != nil {
		log.Err(err).Msg("RecordingImpl::GetRecording")
		return nil, err
	}
	recording.SetLocation(valueobject.FilePath(tmpLocation))
	return recording, nil
}

func (r RecordingImpl) ListRecordings(ctx context.Context, sort []valueobject.Sort, filters []valueobject.Filter, workspaceID string, page, limit int64) ([]*aggregate.Recording, int64, error) {
	mapFiltersToProto := make([]*commons.Filter, 0)

	for _, f := range filters {
		mapFiltersToProto = append(mapFiltersToProto, &commons.Filter{
			Key:    f.Key,
			Values: f.Value,
		})
	}

	parsedFilters, err := prepareFiltersList(mapFiltersToProto, workspaceID)
	if err != nil {
		return nil, 0, err
	}

	mapSortToProto := make([]*commons.Sort, 0)
	for _, s := range sort {
		mapSortToProto = append(mapSortToProto, &commons.Sort{
			Key:   s.Key,
			Value: sortToProto(s.Value),
		})
	}

	parsedSorts, err := prepareSortList(mapSortToProto)
	if err != nil {
		return nil, 0, err
	}

	count, err := r.recordingRepository.Count(ctx, parsedFilters)
	if err != nil {
		return nil, 0, ErrUnknown
	}

	recordings, err := r.recordingRepository.List(ctx, parsedSorts, parsedFilters, page, limit)
	if err != nil {
		return nil, 0, ErrUnknown
	}

	return recordings, count, nil
}

func sortToProto(v int64) commons.SortValue {
	if v == 1 {
		return commons.SortValue_ASC
	}

	return commons.SortValue_DESC
}

func (r RecordingImpl) CountRecordings(ctx context.Context, filters []valueobject.Filter, workspaceID string) (int64, int64, error) {
	filterReq := bson.D{}

	for _, f := range filters {
		filterReq = append(filterReq, primitive.E{
			Key:   f.Key,
			Value: f.Value,
		})
	}

	filterReq = append(filterReq, primitive.E{
		Key:   "metadata.workspace_id",
		Value: workspaceID,
	})

	count, err := r.recordingRepository.Count(ctx, filterReq)
	if err != nil {
		return 0, 0, ErrUnknown
	}

	totalSize, err := r.recordingRepository.GetTotalSize(ctx, filterReq)
	if err != nil {
		return 0, 0, ErrUnknown
	}

	return count, totalSize, nil
}

func (r RecordingImpl) UploadRecording(ctx context.Context, data []byte, eventID, workspaceID string) error {
	reader := bytes.NewReader(data)
	zipReader, err := zip.NewReader(reader, int64(len(data)))
	if err != nil {
		return err
	}

	extractDir, err := os.MkdirTemp("files", "unzip")
	if err != nil {
		return err
	}
	defer os.RemoveAll(extractDir) // Clean up the directory after use

	err = r.extractAndUpload(ctx, zipReader, eventID, workspaceID)
	if err != nil {
		return err
	}

	return nil
}

func (r RecordingImpl) DeleteRecording(ctx context.Context, workspaceID, UUID string) error {
	recording, err := r.recordingRepository.Get(ctx, bson.D{{Key: "metadata.workspace_id", Value: workspaceID}}, UUID)
	if err != nil {
		return ErrRecordingNotfound
	}

	err = r.recordingRepository.Delete(ctx, bson.D{}, string(recording.GetUUID()))
	if err != nil {
		return ErrUnknown
	}

	err = r.s3Service.Delete(ctx, string(recording.GetLocation()))
	if err != nil {
		return ErrUnknown
	}

	return nil
}

func (r RecordingImpl) extractAndUpload(ctx context.Context, reader *zip.Reader, eventID, workspaceID string) error {
	for _, f := range reader.File {
		// If the file is a directory, skip it
		if f.FileInfo().IsDir() {
			continue
		}

		// Open the file inside the ZIP archive
		rc, err := f.Open()
		if err != nil {
			return err
		}

		// Read the file content into memory
		var fileBuffer bytes.Buffer
		_, err = io.Copy(&fileBuffer, rc)
		if err != nil {
			rc.Close()
			return err
		}
		rc.Close()

		fileSize := int64(fileBuffer.Len())

		go func(size int64, fileName string, data []byte) {
			newCTX := context.Background()
			ee, err := r.eventService.GetEvent(newCTX, eventID, workspaceID)
			if err != nil {
				log.Err(err).Msg("RecordingImpl::GetEvent")
				return
			}

			location := fmt.Sprintf("organizations/%s/workspaces/%s/systems/%s/triggers/%s/recordings",
				ee.GetMetadata().GetOrganisationId(), ee.GetMetadata().GetWorkspaceId(), ee.GetSystemId(), ee.GetTriggerId())
			recordingID := uuid.NewString()
			finalFileName := fmt.Sprintf("e-%s_r-%s%s", eventID, recordingID, filepath.Ext(fileName))

			// Upload the file directly from memory to S3
			_, err = r.s3Service.Upload(ctx, false, location, finalFileName, data)
			if err != nil {
				log.Err(err).Msg("RecordingImpl::s3Upload")
				return
			}

			err = r.createRecording(newCTX, recordingID, ee, fmt.Sprintf("%s/%s", location, finalFileName), size)
			if err != nil {
				log.Err(err).Msg("RecordingImpl::createRecording")
				return
			}
		}(fileSize, f.Name, fileBuffer.Bytes())
	}

	return nil
}

func (r RecordingImpl) createRecording(ctx context.Context, ID string, event *eventservice.Event, remoteLocation string, size int64) error {
	recording := aggregate.NewRecording(event.GetMetadata().GetOwnerId(), event.GetMetadata().GetWorkspaceId())

	fileType := "UNKNOWN"
	ext, ok := extensionsToType[filepath.Ext(remoteLocation)]
	if ok {
		fileType = string(ext)
	}

	recording.SetUUID(valueobject.ID(fmt.Sprintf("%s-%s", "r", ID)))
	recording.SetEventID(valueobject.ID(event.GetId()))
	recording.SetSystemID(valueobject.ID(event.GetSystemId()))
	recording.SetType(valueobject.Type(fileType))
	recording.SetSize(valueobject.Size(size))
	recording.SetFileExtension(valueobject.FileExtension(filepath.Ext(remoteLocation)))
	recording.SetLocation(valueobject.FilePath(remoteLocation))
	_, err := r.recordingRepository.Create(ctx, &recording)
	if err != nil {
		log.Err(err).Msg("RecordingImpl::createRecording")
		return err
	}

	return nil
}

func prepareFiltersList(req []*commons.Filter, workspaceID string) (bson.D, error) {
	if err := commons.ValidateFilters(recordingFiltersMap, req); err != nil {
		return nil, err
	}

	filters := commons.MapFiltersToDatabaseFields(recordingFiltersMap, req)
	bsonFilters := protoFiltersToBsonFields(filters)
	bsonFilters = append(bsonFilters, primitive.E{
		Key:   "metadata.workspace_id",
		Value: workspaceID,
	})

	return bsonFilters, nil
}

func protoFiltersToBsonFields(req []*commons.Filter) bson.D {
	fields := bson.D{}
	for _, f := range req {
		fields = append(fields, protoFilterToBsonPrimitive(f))
	}

	return fields
}

func protoFilterToBsonPrimitive(f *commons.Filter) primitive.E {
	output := primitive.E{}
	if f == nil {
		return output
	}

	output.Key = f.Key
	values := strings.Split(f.Values, ",")
	processedValues := make([]interface{}, len(values))

	for i, v := range values {
		processedValues[i] = tools.ParseValue(strings.TrimSpace(v))
	}

	output.Value = primitive.M{"$in": processedValues}

	return output
}

func prepareSortList(req []*commons.Sort) (bson.D, error) {
	if err := commons.ValidateSorts(recordingFiltersMap, req); err != nil {
		return nil, err
	}

	sorts := commons.MapSortFieldsToDatabaseFields(recordingFiltersMap, req)

	return protoSortToBsonFields(sorts), nil
}

func protoSortToBsonFields(req []*commons.Sort) bson.D {
	fields := bson.D{}
	for _, f := range req {
		fields = append(fields, protoSortToBsonPrimitive(f))
	}

	return fields
}

func protoSortToBsonPrimitive(f *commons.Sort) primitive.E {
	output := primitive.E{}
	if f == nil {
		return output
	}

	output.Key = f.Key
	switch f.Value {
	case commons.SortValue_DESC:
		output.Value = 1
	case commons.SortValue_ASC:
		output.Value = -1
	default:
		output.Value = 1
	}

	return output
}
