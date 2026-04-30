package files

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Service struct {
	repo        *Repository
	uploadDir   string
	maxFileSize int64
}

func NewService(repo *Repository, uploadDir string, maxFileSize int64) *Service {
	return &Service{repo: repo, uploadDir: uploadDir, maxFileSize: maxFileSize}
}

func (s *Service) MaxFileSize() int64 { return s.maxFileSize }

// Upload はファイルをローカルストレージに保存しメタデータをDBに登録する
func (s *Service) Upload(
	ctx context.Context,
	assocID, uploadedBy uuid.UUID,
	year, month int,
	filename string,
	r io.Reader,
	contentType string,
) (*FileResponse, error) {
	// 保存ディレクトリ: /app/uploads/{association_id}/{year}/{month}/
	dir := filepath.Join(s.uploadDir, assocID.String(),
		fmt.Sprintf("%04d", year), fmt.Sprintf("%02d", month))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("ディレクトリ作成失敗: %w", err)
	}

	// UUID付きのユニークなファイル名で保存（元ファイル名の拡張子を維持）
	ext := filepath.Ext(filename)
	storedName := uuid.New().String() + ext
	fullPath := filepath.Join(dir, storedName)

	f, err := os.Create(fullPath)
	if err != nil {
		return nil, fmt.Errorf("ファイル作成失敗: %w", err)
	}
	defer f.Close()

	written, err := io.Copy(f, r)
	if err != nil {
		os.Remove(fullPath)
		return nil, fmt.Errorf("ファイル書き込み失敗: %w", err)
	}

	file := &File{
		AssociationID: assocID,
		Year:          year,
		Month:         month,
		Filename:      filename,
		StoragePath:   fullPath,
		FileSize:      written,
		ContentType:   contentType,
		UploadedBy:    uploadedBy,
	}
	if err := s.repo.Save(ctx, file); err != nil {
		os.Remove(fullPath)
		return nil, fmt.Errorf("DBへの保存失敗: %w", err)
	}

	resp := toResponse(file)
	return &resp, nil
}

// Delete はDBをソフトデリートしディスクからも削除する
func (s *Service) Delete(ctx context.Context, id, assocID uuid.UUID) error {
	file, err := s.repo.FindByID(ctx, id, assocID)
	if err != nil {
		return err
	}
	if err := s.repo.SoftDelete(ctx, id, assocID); err != nil {
		return err
	}
	// ディスクからは非同期にしてもよいが、ここでは同期削除
	_ = os.Remove(file.StoragePath)
	return nil
}

// List は年・月フィルタ付きでファイル一覧を返す
func (s *Service) List(ctx context.Context, assocID uuid.UUID, year, month *int) ([]FileResponse, error) {
	files, err := s.repo.List(ctx, assocID, year, month)
	if err != nil {
		return nil, err
	}
	result := make([]FileResponse, len(files))
	for i, f := range files {
		result[i] = toResponse(f)
	}
	return result, nil
}

// Download はファイルのメタデータとシーク可能なリーダーを返す（*os.File）
func (s *Service) Download(ctx context.Context, id, assocID uuid.UUID) (*File, io.ReadSeekCloser, error) {
	file, err := s.repo.FindByID(ctx, id, assocID)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.Open(file.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("ファイルオープン失敗: %w", err)
	}
	return file, f, nil
}
