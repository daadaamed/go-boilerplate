package valueobject

type Metadata struct {
	CreatedAt   int64
	UpdatedAt   int64
	DeletedAt   *int64
	OwnerID     string
	UpdatedBy   string
	DeletedBy   *string
	WorkspaceID string
}
