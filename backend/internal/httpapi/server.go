package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

type Config struct {
	MediaDir      string
	PublicBaseURL string
	AppSecret     string
	SecureCookies bool
}

type API struct {
	db         *pgxpool.Pool
	markdown   goldmark.Markdown
	sanitizer  *bluemonday.Policy
	config     Config
	loginLimit *loginLimiter
}

func New(db *pgxpool.Pool, config Config) http.Handler {
	if config.MediaDir == "" {
		config.MediaDir = "./data/media"
	}
	_ = os.MkdirAll(config.MediaDir, 0o750)
	policy := bluemonday.UGCPolicy()
	policy.AllowElements("video", "source")
	policy.AllowAttrs("src", "controls", "poster", "preload", "type").OnElements("video", "source")
	a := &API{db: db, config: config, markdown: goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(html.WithUnsafe())), sanitizer: policy, loginLimit: newLoginLimiter()}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Use(middleware.Timeout(30*time.Second), securityHeaders, limitBody(32<<20))
	r.Get("/api/healthz", a.health)
	r.Get("/api/posts", a.listPosts)
	r.Get("/api/posts/{slug}", a.getPost)
	r.Get("/api/topics", a.listTopics)
	r.Get("/api/tags", a.listTags)
	r.Get("/api/graph", a.knowledgeGraph)
	r.Get("/api/timeline", a.timeline)
	r.Get("/api/settings", a.publicSettings)
	r.Get("/api/rss.xml", a.rssFeed)
	r.Post("/api/auth/login", a.login)
	r.With(a.withSession, a.requireCSRF).Post("/api/auth/logout", a.logout)
	r.With(a.withSession).Get("/api/auth/session", a.sessionInfo)
	r.Route("/api/admin", func(r chi.Router) {
		r.Use(a.requireAdmin)
		r.Get("/posts", a.adminListPosts)
		r.Post("/posts", a.createPost)
		r.Put("/posts/{id}", a.updatePost)
		r.Delete("/posts/{id}", a.deletePost)
		r.Get("/posts/{id}/revisions", a.listRevisions)
		r.Post("/posts/{id}/revisions/{revisionID}/restore", a.restoreRevision)
		r.Post("/media", a.uploadMedia)
		r.Get("/media", a.listMedia)
		r.Delete("/media/{id}", a.deleteMedia)
		r.Put("/topics", a.replaceTopics)
		r.Delete("/topics/{id}", a.deleteTopic)
		r.Put("/tags/{id}", a.updateTag)
		r.Delete("/tags/{id}", a.deleteTag)
		r.Put("/settings", a.updateSettings)
		r.Post("/totp/setup", a.setupTOTP)
		r.Post("/totp/confirm", a.confirmTOTP)
		r.Delete("/totp", a.disableTOTP)
		r.Put("/password", a.changePassword)
	})
	r.Handle("/media/*", http.StripPrefix("/media/", http.FileServer(http.Dir(config.MediaDir))))
	return r
}

func (a *API) requireAdmin(next http.Handler) http.Handler { return a.withSession(a.requireCSRF(next)) }

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: data:; media-src 'self' https: blob:; frame-src https://open.spotify.com https://music.apple.com https://music.163.com; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'")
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
func decodeJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": fmt.Sprintf("%s", message)})
}
func normalizedBaseURL(raw string) string { return strings.TrimRight(raw, "/") }
