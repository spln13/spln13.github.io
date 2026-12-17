package httpapi

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type mediaItem struct {
	ID           int64     `json:"id"`
	URL          string    `json:"url"`
	OriginalName string    `json:"originalName"`
	ContentType  string    `json:"contentType"`
	ByteSize     int64     `json:"byteSize"`
	Width        *int      `json:"width,omitempty"`
	Height       *int      `json:"height,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

var allowedMediaTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true, "audio/mpeg": true, "audio/mp4": true, "audio/ogg": true, "video/mp4": true, "video/webm": true}

func (a *API) uploadMedia(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, 400, "invalid upload")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, "file is required")
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	sample, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) && errors.Is(err, bufio.ErrBufferFull) == false {
		writeError(w, 400, "could not read file")
		return
	}
	contentType := http.DetectContentType(sample)
	if !allowedMediaTypes[contentType] {
		writeError(w, 415, "unsupported media type")
		return
	}
	exts, _ := mime.ExtensionsByType(contentType)
	ext := ".bin"
	if len(exts) > 0 {
		ext = exts[0]
	}
	token, err := randomToken(18)
	if err != nil {
		writeError(w, 500, "could not create media name")
		return
	}
	month := time.Now().UTC().Format("2006/01")
	objectKey := month + "/" + token + ext
	targetDir := filepath.Join(a.config.MediaDir, month)
	if err = os.MkdirAll(targetDir, 0o750); err != nil {
		writeError(w, 500, "could not create media directory")
		return
	}
	target := filepath.Join(a.config.MediaDir, filepath.FromSlash(objectKey))
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		writeError(w, 500, "could not save media")
		return
	}
	size, copyErr := io.Copy(out, reader)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(target)
		writeError(w, 500, "could not save media")
		return
	}
	if size > 25<<20 {
		_ = os.Remove(target)
		writeError(w, 413, "media must be 25 MB or smaller")
		return
	}
	var width, height *int
	if strings.HasPrefix(contentType, "image/") {
		if saved, err := os.Open(target); err == nil {
			if config, _, err := image.DecodeConfig(saved); err == nil {
				width = &config.Width
				height = &config.Height
			}
			_ = saved.Close()
		}
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	checksum, err := fileChecksum(target)
	if err != nil {
		_ = os.Remove(target)
		writeError(w, 500, "could not verify media")
		return
	}
	var item mediaItem
	item.URL = "/media/" + objectKey
	item.OriginalName = filepath.Base(header.Filename)
	item.ContentType = contentType
	item.ByteSize = size
	item.Width = width
	item.Height = height
	err = a.db.QueryRow(r.Context(), `INSERT INTO media(object_key,original_name,content_type,byte_size,width,height,checksum_sha256,created_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id,created_at`, objectKey, item.OriginalName, item.ContentType, item.ByteSize, item.Width, item.Height, checksum, user.ID).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		_ = os.Remove(target)
		writeError(w, 500, "could not record media")
		return
	}
	writeJSON(w, 201, item)
}

func (a *API) listMedia(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT id,object_key,original_name,content_type,byte_size,width,height,created_at FROM media ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		writeError(w, 500, "could not load media")
		return
	}
	defer rows.Close()
	items := []mediaItem{}
	for rows.Next() {
		var item mediaItem
		var key string
		if err := rows.Scan(&item.ID, &key, &item.OriginalName, &item.ContentType, &item.ByteSize, &item.Width, &item.Height, &item.CreatedAt); err != nil {
			writeError(w, 500, "could not read media")
			return
		}
		item.URL = "/media/" + key
		items = append(items, item)
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (a *API) deleteMedia(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid media id")
		return
	}
	var key string
	if err = a.db.QueryRow(r.Context(), `DELETE FROM media WHERE id=$1 RETURNING object_key`, id).Scan(&key); errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "media not found")
		return
	} else if err != nil {
		writeError(w, 500, "could not delete media")
		return
	}
	target := filepath.Join(a.config.MediaDir, filepath.FromSlash(key))
	relative, err := filepath.Rel(a.config.MediaDir, target)
	if err == nil && !strings.HasPrefix(relative, "..") {
		_ = os.Remove(target)
	}
	w.WriteHeader(204)
}

func fileChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
