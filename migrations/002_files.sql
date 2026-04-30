-- ファイル管理テーブル

CREATE TABLE IF NOT EXISTS files (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    association_id  UUID         NOT NULL REFERENCES associations(id),
    year            INTEGER      NOT NULL CHECK (year >= 2000 AND year <= 2099),
    month           INTEGER      NOT NULL CHECK (month >= 1 AND month <= 12),
    filename        VARCHAR(255) NOT NULL,
    storage_path    VARCHAR(500) NOT NULL,
    file_size       BIGINT       NOT NULL DEFAULT 0,
    content_type    VARCHAR(100) NOT NULL DEFAULT 'application/octet-stream',
    uploaded_by     UUID         NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_files_association_id ON files(association_id);
CREATE INDEX IF NOT EXISTS idx_files_year_month     ON files(association_id, year, month);
