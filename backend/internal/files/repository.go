package files

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("file not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, f *File) error {
	const q = `
		INSERT INTO files
		  (association_id, year, month, filename, storage_path, file_size, content_type, uploaded_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, q,
		f.AssociationID, f.Year, f.Month,
		f.Filename, f.StoragePath, f.FileSize, f.ContentType, f.UploadedBy,
	).Scan(&f.ID, &f.CreatedAt)
}

// FindByID は自治会の所有確認込みでファイルを取得する
func (r *Repository) FindByID(ctx context.Context, id, assocID uuid.UUID) (*File, error) {
	const q = `
		SELECT id, association_id, year, month, filename, storage_path,
		       file_size, content_type, uploaded_by, created_at
		FROM   files
		WHERE  id = $1 AND association_id = $2 AND deleted_at IS NULL
	`
	var f File
	err := r.db.QueryRow(ctx, q, id, assocID).Scan(
		&f.ID, &f.AssociationID, &f.Year, &f.Month, &f.Filename, &f.StoragePath,
		&f.FileSize, &f.ContentType, &f.UploadedBy, &f.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &f, err
}

// List は年・月でフィルタしてファイル一覧を返す（新しい順）
func (r *Repository) List(ctx context.Context, assocID uuid.UUID, year, month *int) ([]*File, error) {
	q := `
		SELECT id, association_id, year, month, filename, storage_path,
		       file_size, content_type, uploaded_by, created_at
		FROM   files
		WHERE  association_id = $1 AND deleted_at IS NULL
	`
	args := []any{assocID}
	idx := 2
	if year != nil {
		q += ` AND year = $` + placeholder(idx)
		args = append(args, *year)
		idx++
	}
	if month != nil {
		q += ` AND month = $` + placeholder(idx)
		args = append(args, *month)
	}
	q += ` ORDER BY year DESC, month DESC, created_at DESC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*File
	for rows.Next() {
		var f File
		if err := rows.Scan(
			&f.ID, &f.AssociationID, &f.Year, &f.Month, &f.Filename, &f.StoragePath,
			&f.FileSize, &f.ContentType, &f.UploadedBy, &f.CreatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, &f)
	}
	return result, rows.Err()
}

func (r *Repository) SoftDelete(ctx context.Context, id, assocID uuid.UUID) error {
	const q = `
		UPDATE files SET deleted_at = $1
		WHERE id = $2 AND association_id = $3 AND deleted_at IS NULL
	`
	tag, err := r.db.Exec(ctx, q, time.Now(), id, assocID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func placeholder(n int) string {
	return strconv.Itoa(n)
}
