package files

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// File はDBに保存するファイルのエンティティ
type File struct {
	ID            uuid.UUID
	AssociationID uuid.UUID
	Year          int
	Month         int
	Filename      string
	StoragePath   string
	FileSize      int64
	ContentType   string
	UploadedBy    uuid.UUID
	CreatedAt     time.Time
}

// FileResponse はAPIレスポンス用DTO
type FileResponse struct {
	ID            uuid.UUID `json:"id"`
	AssociationID uuid.UUID `json:"association_id"`
	Year          int       `json:"year"`
	Month         int       `json:"month"`
	Filename      string    `json:"filename"`
	FileSize      int64     `json:"file_size"`
	ContentType   string    `json:"content_type"`
	UploadedBy    uuid.UUID `json:"uploaded_by"`
	CreatedAt     time.Time `json:"created_at"`
}

func toResponse(f *File) FileResponse {
	return FileResponse{
		ID:            f.ID,
		AssociationID: f.AssociationID,
		Year:          f.Year,
		Month:         f.Month,
		Filename:      f.Filename,
		FileSize:      f.FileSize,
		ContentType:   f.ContentType,
		UploadedBy:    f.UploadedBy,
		CreatedAt:     f.CreatedAt,
	}
}

// IsPDF はPDFファイルかどうかを返す
func (f *File) IsPDF() bool {
	return f.ContentType == "application/pdf" ||
		strings.HasSuffix(strings.ToLower(f.Filename), ".pdf")
}
