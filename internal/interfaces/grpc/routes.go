package grpc

import (
	"bytes"
	"context"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/aggregate"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/enums"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/valueobject"
	"gitlab.com/heex/backend/protobuf-generated/go/commons"
	recordingservice "gitlab.com/heex/backend/protobuf-generated/go/recording-service"
	"io"
	"math"
)

func (s *Server) GetRecording(ctx context.Context, req *recordingservice.GetRecordingParams) (*recordingservice.Recording, error) {
	recording, err := s.recordingService.GetRecording(ctx, req.GetWorkspaceId(), req.GetId())
	if err != nil {
		return nil, err
	}

	return recordingDomainToProto(recording), nil
}

func (s *Server) ListRecordings(ctx context.Context, req *recordingservice.ListRecordingsParams) (*recordingservice.Recordings, error) {
	filters := make([]valueobject.Filter, 0)
	for _, filter := range req.Filters {
		f := valueobject.Filter{
			Key:   filter.Key,
			Value: filter.Values,
		}
		filters = append(filters, f)
	}

	sorts := make([]valueobject.Sort, 0)
	for _, sort := range req.Sorts {
		so := valueobject.Sort{
			Key:   sort.Key,
			Value: parseSortValue(sort.Value),
		}
		sorts = append(sorts, so)
	}

	p, l := handlePagination(req.GetPage(), req.GetLimit())
	recordings, count, err := s.recordingService.ListRecordings(ctx, sorts, filters, req.GetWorkspaceId(), p, l)
	if err != nil {
		return nil, err
	}

	response := make([]*recordingservice.Recording, 0)
	for _, recording := range recordings {
		r := recordingDomainToProto(recording)
		response = append(response, r)
	}

	return &recordingservice.Recordings{
		Recordings: response,
		Pagination: &commons.Pagination{
			TotalPages:  calculateTotalPages(count, l),
			CurrentPage: calculateCurrentPage(p, l),
			Limit:       l,
			Count:       count,
		},
	}, nil
}

func (s *Server) CountRecordings(ctx context.Context, req *recordingservice.CountRecordingsParams) (*recordingservice.CountRecordingsResponse, error) {
	filters := make([]valueobject.Filter, 0)
	for _, filter := range req.Filters {
		f := valueobject.Filter{
			Key:   filter.Key,
			Value: filter.Values,
		}
		filters = append(filters, f)
	}

	count, totalSize, err := s.recordingService.CountRecordings(ctx, filters, req.GetWorkspaceId())
	if err != nil {
		return nil, err
	}

	return &recordingservice.CountRecordingsResponse{
		TotalRecordings: count,
		TotalSize:       totalSize,
	}, nil
}

func (s *Server) DeleteRecording(ctx context.Context, req *recordingservice.DeleteRecordingParams) (*commons.Response, error) {
	err := s.recordingService.DeleteRecording(ctx, req.GetWorkspaceId(), req.GetId())
	if err != nil {
		return nil, err
	}

	return &commons.Response{Message: "ok"}, nil
}

func (s *Server) Upload(stream recordingservice.RecordingService_UploadServer) error {
	var fileBuffer bytes.Buffer
	eventId, workspaceId := "", ""

	for {
		req, err := stream.Recv()

		if req.GetEventId() != "" {
			eventId = req.GetEventId()
		}

		if req.GetWorkspaceId() != "" {
			workspaceId = req.GetWorkspaceId()
		}
		if err == io.EOF {
			// Call the service to handle the file after receiving all chunks
			err = s.recordingService.UploadRecording(context.Background(), fileBuffer.Bytes(), eventId, workspaceId)
			if err != nil {
				return err
			}

			return stream.SendAndClose(&commons.Response{
				Message: "File uploaded and processed successfully",
			})
		}
		if err != nil {
			return err
		}

		// Write the received chunk to the buffer
		_, err = fileBuffer.Write(req.GetChunk())
		if err != nil {
			return err
		}
	}
}

func recordingDomainToProto(recording *aggregate.Recording) *recordingservice.Recording {
	return &recordingservice.Recording{
		Id:            string(recording.GetUUID()),
		EventId:       string(recording.GetEventID()),
		Type:          mapDomainTypeToProto(enums.FileType(recording.GetType())),
		Size:          float32(recording.GetSize()),
		FileExtension: string(recording.GetFileExtension()),
		Location:      string(recording.GetLocation()),
		Metadata: &commons.Metadata{
			CreatedAt:   recording.GetMetadata().CreatedAt,
			UpdatedAt:   recording.GetMetadata().UpdatedAt,
			OwnerId:     recording.GetMetadata().OwnerID,
			UpdatedBy:   recording.GetMetadata().UpdatedBy,
			WorkspaceId: recording.GetMetadata().WorkspaceID,
		},
	}
}

func mapDomainTypeToProto(recordingType enums.FileType) recordingservice.RecordingType {
	types := map[enums.FileType]recordingservice.RecordingType{
		enums.Image:      recordingservice.RecordingType_IMAGE,
		enums.Video:      recordingservice.RecordingType_VIDEO,
		enums.Mcap:       recordingservice.RecordingType_MCAP,
		enums.PointCloud: recordingservice.RecordingType_POINT_CLOUD,
		enums.Ros:        recordingservice.RecordingType_ROS,
		enums.Ros2:       recordingservice.RecordingType_ROS2,
		enums.Txt:        recordingservice.RecordingType_TXT,
	}

	t, ok := types[recordingType]
	if !ok {
		return recordingservice.RecordingType_UNKNOWN
	}

	return t
}
func parseSortValue(val commons.SortValue) int64 {
	res := -1
	if val == commons.SortValue_ASC {
		res = 1
	}

	return int64(res)
}

func calculateTotalPages(count, limit int64) int64 {
	if count == 0 || limit == 0 {
		return 0
	}
	return int64(math.Ceil(float64(count) / float64(limit)))
}

func calculateCurrentPage(offset, limit int64) int64 {
	if offset == 0 || limit == 0 {
		return 1
	}
	return (offset / limit) + 1
}

func handlePagination(page, limit int64) (offset int64, limitResult int64) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10 // default limit if it's not provided or invalid
	}

	offset = (page - 1) * limit
	limitResult = limit
	return
}
