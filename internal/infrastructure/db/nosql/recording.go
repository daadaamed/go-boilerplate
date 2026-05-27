package nosql

import (
	"context"
	"errors"
	"github.com/rs/zerolog/log"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/aggregate"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/valueobject"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type RecordingRepository struct {
	collection *mongo.Collection
}

type recordingDocument struct {
	ID            string   `bson:"_id,omitempty"`
	UUID          string   `bson:"uuid"`
	EventID       string   `bson:"event_id"`
	SystemID      string   `bson:"system_id"`
	Type          string   `bson:"type"`
	Size          int64    `bson:"size"`
	FileExtension string   `bson:"file_extension"`
	Location      string   `bson:"location"`
	Metadata      Metadata `bson:"metadata"`
}

type Metadata struct {
	CreatedAt   int64   `bson:"created_at"`
	UpdatedAt   int64   `bson:"updated_at"`
	DeletedAt   *int64  `bson:"deleted_at"`
	OwnerID     string  `bson:"owner_id"`
	UpdatedBy   string  `bson:"updated_by"`
	DeletedBy   *string `bson:"deleted_by"`
	WorkspaceID string  `bson:"workspace_id"`
}

type Recording interface {
	Get(ctx context.Context, filters bson.D, ID string) (*aggregate.Recording, error)
	List(ctx context.Context, sort, filters bson.D, page, limit int64) ([]*aggregate.Recording, error)
	Count(ctx context.Context, filters bson.D) (int64, error)
	GetTotalSize(ctx context.Context, filters bson.D) (int64, error)
	Create(ctx context.Context, req *aggregate.Recording) (*aggregate.Recording, error)
	Update(ctx context.Context, ID string, req *aggregate.Recording) (*aggregate.Recording, error)
	Delete(ctx context.Context, filters bson.D, ID string) error
}

func NewRecordingRepository(c *mongo.Database) *RecordingRepository {
	return &RecordingRepository{
		collection: c.Collection("recordings"),
	}
}

func (rr RecordingRepository) Get(ctx context.Context, filters bson.D, ID string) (*aggregate.Recording, error) {
	var recording recordingDocument
	f := bson.D{
		{Key: "uuid", Value: ID},
		{Key: "deleted_at", Value: nil},
	}

	filters = append(filters, f...)
	err := rr.collection.FindOne(ctx, filters, nil).Decode(&recording)
	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		log.Err(err).Msg("RecordingRepository::[Get:FindOne]")
		return nil, mongo.ErrNoDocuments
	}

	if err != nil {
		log.Err(err).Msg("RecordingRepository::[Get]")
		return nil, errors.New("unknown error")
	}

	return toRecordingAggregate(&recording), nil
}

func (rr RecordingRepository) List(ctx context.Context, sort, filters bson.D, page, limit int64) ([]*aggregate.Recording, error) {
	option := options.Find()
	option.SetSkip(page)
	option.SetLimit(limit)

	if sort != nil {
		option.SetSort(sort)
	}

	var recordings []*recordingDocument

	f := bson.D{{
		Key:   "deleted_at",
		Value: nil,
	}}
	f = append(f, filters...)

	cursor, err := rr.collection.Find(ctx, f, option)
	if err != nil {
		log.Err(err).Msg("RecordingRepository::[List]")
		return nil, errors.New("unknown error")
	}

	if err = cursor.All(ctx, &recordings); err != nil {
		log.Err(err).Msg("RecordingRepository::[List]")
		return nil, errors.New("unknown error")
	}

	return toRecordingsAggregate(recordings), nil
}

func (rr *RecordingRepository) Count(ctx context.Context, filters bson.D) (int64, error) {
	filters = append(filters, bson.D{{Key: "metadata.deleted_at", Value: nil}}...)
	opts := options.Count().SetHint("_id_")
	count, err := rr.collection.CountDocuments(ctx, filters, opts)
	if err != nil && errors.Is(err, mongo.ErrNoDocuments) {
		log.Err(err).Msg("RecordingRepository::[Count]")
		return 0, mongo.ErrNoDocuments
	}

	if err != nil {
		log.Err(err).Msg("RecordingRepository::[Count]")
		return 0, errors.New("unknown error")
	}

	return count, nil
}

func (rr *RecordingRepository) GetTotalSize(ctx context.Context, filters bson.D) (int64, error) {
	type TotalSizeResult struct {
		TotalSize int64 `bson:"totalSize"`
	}

	filters = append(filters, bson.D{{Key: "metadata.deleted_at", Value: nil}}...)

	pipeline := mongo.Pipeline{
		{
			{Key: "$match", Value: filters},
		},
		{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: nil},
				{Key: "totalSize", Value: bson.D{{Key: "$sum", Value: "$size"}}},
			}},
		},
	}

	cur, err := rr.collection.Aggregate(ctx, pipeline)
	if err != nil {
		log.Err(err).Msg("RecordingRepository::[GetTotalSize]")
		return 0, mongo.ErrNoDocuments
	}

	var result TotalSizeResult

	if cur.Next(ctx) {
		if err := cur.Decode(&result); err != nil {
			log.Err(err).Msg("RecordingRepository::[GetTotalSize]")
			return 0, err
		}
		return result.TotalSize, nil
	}

	return 0, nil
}

func (rr RecordingRepository) Create(ctx context.Context, req *aggregate.Recording) (*aggregate.Recording, error) {
	_, err := rr.collection.InsertOne(ctx, toRecordingDocument(req))
	if err != nil {
		log.Err(err).Msg("RecordingRepository::[Create]")
		return nil, errors.New("cannot create recording")
	}

	return req, nil
}

func (rr RecordingRepository) Update(ctx context.Context, ID string, req *aggregate.Recording) (*aggregate.Recording, error) {
	filter := bson.D{{Key: "uuid", Value: ID}, {Key: "deleted_at", Value: nil}}
	option := options.FindOneAndUpdate().SetReturnDocument(options.After)

	update := bson.D{{Key: "$set", Value: toRecordingDocument(req)}}
	var recording recordingDocument
	err := rr.collection.FindOneAndUpdate(ctx, filter, update, option).Decode(&recording)
	if err != nil {
		log.Err(err).Msg("RecordingRepository::[Update]")
		return nil, errors.New("cannot update document")
	}

	return toRecordingAggregate(&recording), nil
}

func (rr RecordingRepository) Delete(ctx context.Context, filters bson.D, ID string) error {
	t := time.Now().Unix()
	updatedAt := t

	f := bson.D{{
		Key:   "deleted_at",
		Value: nil,
	}, {Key: "uuid", Value: ID}}
	f = append(f, filters...)

	update := bson.D{{Key: "$set", Value: bson.M{"deleted_at": updatedAt}}}
	err := rr.collection.FindOneAndUpdate(ctx, f, update, nil).Err()
	if err != nil {
		log.Err(err).Msg("RecordingRepository::[Delete]")
		return errors.New("cannot delete document")
	}

	return nil
}

func toRecordingDocument(r *aggregate.Recording) *recordingDocument {
	return &recordingDocument{
		UUID:          string(r.GetUUID()),
		EventID:       string(r.GetEventID()),
		SystemID:      string(r.GetSystemID()),
		Type:          string(r.GetType()),
		Size:          int64(r.GetSize()),
		FileExtension: string(r.GetFileExtension()),
		Location:      string(r.GetLocation()),
		Metadata:      Metadata(r.GetMetadata()),
	}
}

func toRecordingAggregate(r *recordingDocument) *aggregate.Recording {
	recording := aggregate.NewRecording(r.Metadata.OwnerID, r.Metadata.WorkspaceID)

	recording.SetUUID(valueobject.ID(r.UUID))
	recording.SetEventID(valueobject.ID(r.EventID))
	recording.SetSystemID(valueobject.ID(r.SystemID))
	recording.SetType(valueobject.Type(r.Type))
	recording.SetSize(valueobject.Size(r.Size))
	recording.SetFileExtension(valueobject.FileExtension(r.FileExtension))
	recording.SetLocation(valueobject.FilePath(r.Location))
	recording.SetMetadata(valueobject.Metadata{
		CreatedAt:   r.Metadata.CreatedAt,
		UpdatedAt:   r.Metadata.UpdatedAt,
		OwnerID:     r.Metadata.OwnerID,
		UpdatedBy:   r.Metadata.UpdatedBy,
		WorkspaceID: r.Metadata.WorkspaceID,
	})

	return &recording
}

func toRecordingsAggregate(recordings []*recordingDocument) []*aggregate.Recording {
	res := make([]*aggregate.Recording, 0)

	for _, recording := range recordings {
		res = append(res, toRecordingAggregate(recording))
	}

	return res
}
