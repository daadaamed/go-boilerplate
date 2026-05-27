package aggregate

import (
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/entity"
	"gitlab.com/heex/backend/golang-boilerplate/internal/domain/valueobject"
	"time"
)

type Recording struct {
	recording *entity.Recording
	metadata  valueobject.Metadata
}

func NewRecording(ownerID, workspaceID string) Recording {
	t := time.Now().Unix()

	return Recording{
		recording: new(entity.Recording),
		metadata: valueobject.Metadata{
			CreatedAt:   t,
			UpdatedAt:   t,
			DeletedAt:   nil,
			OwnerID:     ownerID,
			UpdatedBy:   ownerID,
			DeletedBy:   nil,
			WorkspaceID: workspaceID,
		},
	}
}

func (r *Recording) GetUUID() valueobject.ID {
	if r.recording == nil {
		return ""
	}

	return r.recording.UUID
}

func (r *Recording) SetUUID(uuid valueobject.ID) {
	if r.recording == nil {
		return
	}

	r.recording.UUID = uuid
}

func (r *Recording) GetEventID() valueobject.ID {
	if r.recording == nil {
		return ""
	}

	return r.recording.EventID
}

func (r *Recording) SetEventID(eventID valueobject.ID) {
	if r.recording == nil {
		return
	}

	r.recording.EventID = eventID
}

func (r *Recording) GetSystemID() valueobject.ID {
	if r.recording == nil {
		return ""
	}

	return r.recording.SystemID
}

func (r *Recording) SetSystemID(systemID valueobject.ID) {
	if r.recording == nil {
		return
	}

	r.recording.SystemID = systemID
}

func (r *Recording) GetType() valueobject.Type {
	if r.recording == nil {
		return ""
	}

	return r.recording.Type
}

func (r *Recording) SetType(recordingType valueobject.Type) {
	if r.recording == nil {
		return
	}

	r.recording.Type = recordingType
}

func (r *Recording) GetSize() valueobject.Size {
	if r.recording == nil {
		return 0
	}

	return r.recording.Size
}

func (r *Recording) SetSize(size valueobject.Size) {
	if r.recording == nil {
		return
	}

	r.recording.Size = size
}

func (r *Recording) GetFileExtension() valueobject.FileExtension {
	if r.recording == nil {
		return ""
	}

	return r.recording.FileExtension
}

func (r *Recording) SetFileExtension(fileExtension valueobject.FileExtension) {
	if r.recording == nil {
		return
	}

	r.recording.FileExtension = fileExtension
}

func (r *Recording) GetLocation() valueobject.FilePath {
	if r.recording == nil {
		return ""
	}

	return r.recording.Location
}

func (r *Recording) SetLocation(location valueobject.FilePath) {
	if r.recording == nil {
		return
	}

	r.recording.Location = location
}

func (r *Recording) GetMetadata() valueobject.Metadata {
	return r.metadata
}

func (r *Recording) SetMetadata(metadata valueobject.Metadata) {
	r.metadata = metadata
}
