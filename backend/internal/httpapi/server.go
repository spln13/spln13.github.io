package httpapi

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type API struct {
	db         *pgxpool.Pool
	adminToken string
	markdown   goldmark.Markdown
	sanitizer  *bluemonday.Policy
}

type post struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Markdown    string     `json:"markdown,omitempty"`
	HTML        string     `json:"html,omitempty"`
	PlainText   string     `json:"plainText,omitempty"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func New(db *pgxpool.Pool, adminToken string) http.Handler {
	a := &API{db: db, adminToken: adminToken, markdown: goldmark.New(goldmark.WithExtensions(extension.GFM)), sanitizer: bluemonday.UGCPolicy()}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(securityHeaders)
	r.Use(limitBody(2 << 20))
	r.Get("/api/healthz", a.health)
	r.Get("/api/posts", a.listPosts)
	r.Get("/api/posts/{slug}", a.getPost)
	r.Route("/api/admin", func(r chi.Router) {
		r.Use(a.requireBootstrapToken)
		r.Post("/posts", a.createPost)
	})
	return r
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listPosts(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	topic := strings.TrimSpace(r.URL.Query().Get("topic"))
	limit := clampInt(r.URL.Query().Get("limit"), 20, 1, 50)
	offset := clampInt(r.URL.Query().Get("offset"), 0, 0, 10000)

	rows, err := a.db.Query(r.Context(), `
		SELECT DISTINCT p.id, p.slug, p.title, p.summary, p.status, p.published_at, p.created_at, p.updated_at
		FROM posts p
		LEFT JOIN post_tags pt ON pt.post_id = p.id
		LEFT JOIN tags t ON t.id = pt.tag_id
		LEFT JOIN post_topics pc ON pc.post_id = p.id
		LEFT JOIN topics c ON c.id = pc.topic_id
		WHERE p.status = 'published'
		  AND ($1 = '' OR p.title ILIKE '%' || $1 || '%' OR p.plain_text ILIKE '%' || $1 || '%' OR t.name ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR t.slug = $2)
		  AND ($3 = '' OR c.slug = $3)
		ORDER BY p.published_at DESC NULLS LAST
		LIMIT $4 OFFSET $5`, q, tag, topic, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load posts")
		return
	}
	defer rows.Close()

	items := make([]post, 0)
	for rows.Next() {
		var item post
		if err := rows.Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.Status, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read posts")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (a *API) getPost(w http.ResponseWriter, r *http.Request) {
	var item post
	err := a.db.QueryRow(r.Context(), `SELECT id, slug, title, summary, rendered_html, status, published_at, created_at, updated_at FROM posts WHERE slug = $1 AND status = 'published'`, chi.URLParam(r, "slug")).Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.HTML, &item.Status, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load post")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) createPost(w http.ResponseWriter, r *http.Request) {
	var input struct{ Slug, Title, Summary, Markdown, Status string }
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	input.Slug, input.Title, input.Status = strings.TrimSpace(input.Slug), strings.TrimSpace(input.Title), strings.TrimSpace(input.Status)
	if input.Slug == "" || input.Title == "" || len(input.Slug) > 180 || len(input.Title) > 240 {
		writeError(w, http.StatusBadRequest, "slug and title are required")
		return
	}
	if input.Status == "" {
		input.Status = "draft"
	}
	if input.Status != "draft" && input.Status != "published" {
		writeError(w, http.StatusBadRequest, "invalid status")
		return
	}

	var rendered bytes.Buffer
	if err := a.markdown.Convert([]byte(input.Markdown), &rendered); err != nil {
		writeError(w, http.StatusBadRequest, "invalid markdown")
		return
	}
	safeHTML := a.sanitizer.Sanitize(rendered.String())
	plainText := strings.Join(strings.Fields(bluemonday.StrictPolicy().Sanitize(input.Markdown)), " ")

	var item post
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO posts (slug, title, summary, markdown_source, rendered_html, plain_text, status, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CASE WHEN $7 = 'published' THEN now() ELSE NULL END)
		RETURNING id, slug, title, summary, markdown_source, rendered_html, plain_text, status, published_at, created_at, updated_at`, input.Slug, input.Title, input.Summary, input.Markdown, safeHTML, plainText, input.Status).Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.Markdown, &item.HTML, &item.PlainText, &item.Status, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusConflict, "post could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *API) requireBootstrapToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if a.adminToken == "" || len(provided) != len(a.adminToken) || subtle.ConstantTimeCompare([]byte(provided), []byte(a.adminToken)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
func limitBody(max int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, max)
			next.ServeHTTP(w, r)
		})
	}
}
func clampInt(raw string, fallback, min, max int) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": fmt.Sprintf("%s", message)})
}
