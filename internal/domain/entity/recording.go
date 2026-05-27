package entity

import "gitlab.com/heex/backend/golang-boilerplate/internal/domain/valueobject"

type Recording struct {
	ID            valueobject.ID
	UUID          valueobject.ID
	EventID       valueobject.ID
	SystemID      valueobject.ID
	Type          valueobject.Type
	Size          valueobject.Size
	FileExtension valueobject.FileExtension
	Location      valueobject.FilePath
	Metadata      valueobject.Metadata
}
