package files

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/oimoworks/circular-board-v2/backend/internal/auth"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Upload godoc
// POST /api/v1/files  （管理者のみ）
// multipart/form-data: file, year, month
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())

	if err := r.ParseMultipartForm(h.svc.MaxFileSize()); err != nil {
		jsonError(w, http.StatusBadRequest, "ファイルサイズが上限を超えています")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "fileフィールドが必要です")
		return
	}
	defer file.Close()

	year, err := parseIntField(r, "year", 2000, 2099)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	month, err := parseIntField(r, "month", 1, 12)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	resp, err := h.svc.Upload(r.Context(), claims.AssociationID, claims.UserID,
		year, month, header.Filename, file, contentType)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "アップロードに失敗しました")
		return
	}
	jsonOK(w, http.StatusCreated, resp)
}

// Delete godoc
// DELETE /api/v1/files/{id}  （管理者のみ）
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "不正なファイルIDです")
		return
	}

	if err := h.svc.Delete(r.Context(), id, claims.AssociationID); err != nil {
		if errors.Is(err, ErrNotFound) {
			jsonError(w, http.StatusNotFound, "ファイルが見つかりません")
			return
		}
		jsonError(w, http.StatusInternalServerError, "削除に失敗しました")
		return
	}
	jsonOK(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// List godoc
// GET /api/v1/files?year=2026&month=4
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())

	var year, month *int
	if v := r.URL.Query().Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "yearは整数で指定してください")
			return
		}
		year = &n
	}
	if v := r.URL.Query().Get("month"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "monthは整数で指定してください")
			return
		}
		month = &n
	}

	files, err := h.svc.List(r.Context(), claims.AssociationID, year, month)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "一覧取得に失敗しました")
		return
	}
	if files == nil {
		files = []FileResponse{}
	}
	jsonOK(w, http.StatusOK, files)
}

// Download godoc
// GET /api/v1/files/{id}
// クエリパラメータ ?download=true で Content-Disposition: attachment になる
func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "不正なファイルIDです")
		return
	}

	file, rc, err := h.svc.Download(r.Context(), id, claims.AssociationID)
	if errors.Is(err, ErrNotFound) {
		jsonError(w, http.StatusNotFound, "ファイルが見つかりません")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "ダウンロードに失敗しました")
		return
	}
	defer rc.Close()

	disposition := "inline"
	if r.URL.Query().Get("download") == "true" {
		disposition = "attachment"
	}

	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`%s; filename="%s"`, disposition, file.Filename))
	w.Header().Set("Content-Length", strconv.FormatInt(file.FileSize, 10))
	w.Header().Set("Cache-Control", "private, no-store")

	http.ServeContent(w, r, file.Filename, file.CreatedAt, rc)
}

// --- helpers ---

func parseIntField(r *http.Request, name string, min, max int) (int, error) {
	v := r.FormValue(name)
	if v == "" {
		return 0, fmt.Errorf("%sは必須です", name)
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%sは%d〜%dの整数で指定してください", name, min, max)
	}
	return n, nil
}

func parseUUIDParam(r *http.Request, param string) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, param))
}

func jsonOK(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

