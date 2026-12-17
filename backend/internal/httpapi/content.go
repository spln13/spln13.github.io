package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/microcosm-cc/bluemonday"
)

type post struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Markdown    string     `json:"markdown,omitempty"`
	HTML        string     `json:"html,omitempty"`
	PlainText   string     `json:"plainText,omitempty"`
	CoverURL    string     `json:"coverUrl,omitempty"`
	BGMType     string     `json:"bgmType,omitempty"`
	BGMURL      string     `json:"bgmUrl,omitempty"`
	BGMTitle    string     `json:"bgmTitle,omitempty"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	Tags        []string   `json:"tags"`
	Topics      []string   `json:"topics"`
}

type postInput struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Markdown    string     `json:"markdown"`
	CoverURL    string     `json:"coverUrl"`
	BGMType     string     `json:"bgmType"`
	BGMURL      string     `json:"bgmUrl"`
	BGMTitle    string     `json:"bgmTitle"`
	Status      string     `json:"status"`
	ScheduledAt *time.Time `json:"scheduledAt"`
	Tags        []string   `json:"tags"`
	Topics      []string   `json:"topics"`
}

var validSlug = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

const publicPostsWhere = `(p.status='published' OR (p.status='scheduled' AND p.scheduled_at<=now()))`
const postColumns = `p.id,p.slug,p.title,p.summary,p.markdown_source,p.rendered_html,p.plain_text,COALESCE(p.cover_url,''),COALESCE(p.bgm_type,''),COALESCE(p.bgm_url,''),COALESCE(p.bgm_title,''),p.status,p.published_at,p.scheduled_at,p.created_at,p.updated_at,ARRAY(SELECT t.name FROM tags t JOIN post_tags pt ON pt.tag_id=t.id WHERE pt.post_id=p.id ORDER BY t.name),ARRAY(SELECT c.name FROM topics c JOIN post_topics pc ON pc.topic_id=c.id WHERE pc.post_id=p.id ORDER BY c.name)`

func scanPost(row pgx.Row, item *post) error {
	return row.Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.Markdown, &item.HTML, &item.PlainText, &item.CoverURL, &item.BGMType, &item.BGMURL, &item.BGMTitle, &item.Status, &item.PublishedAt, &item.ScheduledAt, &item.CreatedAt, &item.UpdatedAt, &item.Tags, &item.Topics)
}

func (a *API) listPosts(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	topic := strings.TrimSpace(r.URL.Query().Get("topic"))
	limit := clampInt(r.URL.Query().Get("limit"), 20, 1, 100)
	offset := clampInt(r.URL.Query().Get("offset"), 0, 0, 10000)
	rows, err := a.db.Query(r.Context(), `SELECT `+postColumns+` FROM posts p WHERE `+publicPostsWhere+`
		AND ($1='' OR p.title ILIKE '%'||$1||'%' OR p.plain_text ILIKE '%'||$1||'%' OR EXISTS(SELECT 1 FROM post_tags px JOIN tags tx ON tx.id=px.tag_id WHERE px.post_id=p.id AND tx.name ILIKE '%'||$1||'%'))
		AND ($2='' OR EXISTS(SELECT 1 FROM post_tags px JOIN tags tx ON tx.id=px.tag_id WHERE px.post_id=p.id AND tx.slug=$2))
		AND ($3='' OR EXISTS(SELECT 1 FROM post_topics pcx JOIN topics cx ON cx.id=pcx.topic_id WHERE pcx.post_id=p.id AND cx.slug=$3))
		ORDER BY COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC LIMIT $4 OFFSET $5`, q, tag, topic, limit, offset)
	if err != nil {
		writeError(w, 500, "could not load posts")
		return
	}
	defer rows.Close()
	items := []post{}
	for rows.Next() {
		var item post
		if err := scanPost(rows, &item); err != nil {
			writeError(w, 500, "could not read posts")
			return
		}
		item.Markdown = ""
		item.HTML = ""
		item.PlainText = ""
		items = append(items, item)
	}
	writeJSON(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
}

func (a *API) getPost(w http.ResponseWriter, r *http.Request) {
	var item post
	err := scanPost(a.db.QueryRow(r.Context(), `SELECT `+postColumns+` FROM posts p WHERE p.slug=$1 AND `+publicPostsWhere, chi.URLParam(r, "slug")), &item)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "post not found")
		return
	}
	if err != nil {
		writeError(w, 500, "could not load post")
		return
	}
	item.Markdown = ""
	writeJSON(w, 200, item)
}

func (a *API) adminListPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT `+postColumns+` FROM posts p ORDER BY p.updated_at DESC`)
	if err != nil {
		writeError(w, 500, "could not load posts")
		return
	}
	defer rows.Close()
	items := []post{}
	for rows.Next() {
		var item post
		if err := scanPost(rows, &item); err != nil {
			writeError(w, 500, "could not read posts")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a *API) createPost(w http.ResponseWriter, r *http.Request) {
	var input postInput
	if !decodeJSON(w, r, &input) {
		return
	}
	if message := validatePostInput(&input); message != "" {
		writeError(w, 400, message)
		return
	}
	html, plain, err := a.renderMarkdown(input.Markdown)
	if err != nil {
		writeError(w, 400, "invalid markdown")
		return
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		writeError(w, 500, "could not create post")
		return
	}
	defer tx.Rollback(r.Context())
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO posts(slug,title,summary,markdown_source,rendered_html,plain_text,cover_url,bgm_type,bgm_url,bgm_title,status,published_at,scheduled_at)
		VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),NULLIF($10,''),$11,CASE WHEN $11='published' THEN now() END,$12) RETURNING id`,
		input.Slug, input.Title, input.Summary, input.Markdown, html, plain, input.CoverURL, input.BGMType, input.BGMURL, input.BGMTitle, input.Status, input.ScheduledAt).Scan(&id)
	if err != nil {
		writeError(w, 409, "post could not be created")
		return
	}
	if err = syncTaxonomy(r.Context(), tx, id, input.Tags, input.Topics); err != nil {
		writeError(w, 500, "could not save taxonomy")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, 500, "could not save post")
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "slug": input.Slug})
}

func (a *API) updatePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid post id")
		return
	}
	var input postInput
	if !decodeJSON(w, r, &input) {
		return
	}
	if message := validatePostInput(&input); message != "" {
		writeError(w, 400, message)
		return
	}
	html, plain, err := a.renderMarkdown(input.Markdown)
	if err != nil {
		writeError(w, 400, "invalid markdown")
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		writeError(w, 500, "could not update post")
		return
	}
	defer tx.Rollback(r.Context())
	result, err := tx.Exec(r.Context(), `WITH previous AS (
		INSERT INTO post_revisions(post_id,markdown_source,created_by) SELECT id,markdown_source,$14 FROM posts WHERE id=$13
	)
	UPDATE posts SET slug=$1,title=$2,summary=$3,markdown_source=$4,rendered_html=$5,plain_text=$6,cover_url=NULLIF($7,''),bgm_type=NULLIF($8,''),bgm_url=NULLIF($9,''),bgm_title=NULLIF($10,''),status=$11,
	published_at=CASE WHEN $11='published' THEN COALESCE(published_at,now()) ELSE published_at END,scheduled_at=$12,updated_at=now() WHERE id=$13`,
		input.Slug, input.Title, input.Summary, input.Markdown, html, plain, input.CoverURL, input.BGMType, input.BGMURL, input.BGMTitle, input.Status, input.ScheduledAt, id, user.ID)
	if err != nil {
		writeError(w, 409, "post could not be updated")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, 404, "post not found")
		return
	}
	if err = syncTaxonomy(r.Context(), tx, id, input.Tags, input.Topics); err != nil {
		writeError(w, 500, "could not save taxonomy")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, 500, "could not save post")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) deletePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid post id")
		return
	}
	result, err := a.db.Exec(r.Context(), `DELETE FROM posts WHERE id=$1`, id)
	if err != nil {
		writeError(w, 500, "could not delete post")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, 404, "post not found")
		return
	}
	w.WriteHeader(204)
}

func (a *API) listRevisions(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid post id")
		return
	}
	rows, err := a.db.Query(r.Context(), `SELECT id,markdown_source,created_at FROM post_revisions WHERE post_id=$1 ORDER BY created_at DESC LIMIT 50`, id)
	if err != nil {
		writeError(w, 500, "could not load revisions")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var revisionID int64
		var markdown string
		var created time.Time
		if err := rows.Scan(&revisionID, &markdown, &created); err != nil {
			writeError(w, 500, "could not read revisions")
			return
		}
		items = append(items, map[string]any{"id": revisionID, "markdown": markdown, "createdAt": created})
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a *API) restoreRevision(w http.ResponseWriter, r *http.Request) {
	postID, err1 := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	revisionID, err2 := strconv.ParseInt(chi.URLParam(r, "revisionID"), 10, 64)
	if err1 != nil || err2 != nil {
		writeError(w, 400, "invalid revision id")
		return
	}
	var markdown string
	if err := a.db.QueryRow(r.Context(), `SELECT markdown_source FROM post_revisions WHERE id=$1 AND post_id=$2`, revisionID, postID).Scan(&markdown); errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "revision not found")
		return
	} else if err != nil {
		writeError(w, 500, "could not load revision")
		return
	}
	html, plain, err := a.renderMarkdown(markdown)
	if err != nil {
		writeError(w, 500, "could not render revision")
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	_, err = a.db.Exec(r.Context(), `WITH old AS (INSERT INTO post_revisions(post_id,markdown_source,created_by) SELECT id,markdown_source,$4 FROM posts WHERE id=$1) UPDATE posts SET markdown_source=$2,rendered_html=$3,plain_text=$5,updated_at=now() WHERE id=$1`, postID, markdown, html, user.ID, plain)
	if err != nil {
		writeError(w, 500, "could not restore revision")
		return
	}
	w.WriteHeader(204)
}

func validatePostInput(input *postInput) string {
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Title = strings.TrimSpace(input.Title)
	input.Status = strings.TrimSpace(input.Status)
	input.Tags = uniqueNames(input.Tags)
	input.Topics = uniqueNames(input.Topics)
	if input.Slug == "" || input.Title == "" {
		return "slug and title are required"
	}
	if len(input.Slug) > 180 || !validSlug.MatchString(input.Slug) {
		return "slug must contain lowercase letters, numbers, and hyphens only"
	}
	if len(input.Title) > 240 {
		return "title is too long"
	}
	if input.Status == "" {
		input.Status = "draft"
	}
	if input.Status != "draft" && input.Status != "scheduled" && input.Status != "published" && input.Status != "archived" {
		return "invalid status"
	}
	if input.Status == "scheduled" && input.ScheduledAt == nil {
		return "scheduledAt is required for scheduled posts"
	}
	if input.BGMType != "" && input.BGMType != "upload" && input.BGMType != "external" && input.BGMType != "embed" {
		return "invalid BGM type"
	}
	if input.BGMType != "" && strings.TrimSpace(input.BGMURL) == "" {
		return "BGM URL is required"
	}
	if input.CoverURL != "" && !validAssetURL(input.CoverURL, false) {
		return "invalid cover URL"
	}
	if input.BGMURL != "" && !validAssetURL(input.BGMURL, input.BGMType == "embed") {
		return "invalid BGM URL"
	}
	return ""
}

func validAssetURL(raw string, embed bool) bool {
	if strings.HasPrefix(raw, "/media/") {
		return !embed
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return false
	}
	if !embed {
		return true
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "open.spotify.com" || host == "music.apple.com" || strings.HasSuffix(host, ".music.apple.com") || host == "music.163.com"
}

func (a *API) renderMarkdown(markdown string) (string, string, error) {
	var rendered bytes.Buffer
	if err := a.markdown.Convert([]byte(markdown), &rendered); err != nil {
		return "", "", err
	}
	html := a.sanitizer.Sanitize(rendered.String())
	plain := strings.Join(strings.Fields(bluemonday.StrictPolicy().Sanitize(html)), " ")
	return html, plain, nil
}

func syncTaxonomy(ctx context.Context, tx pgx.Tx, postID int64, tags, topics []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM post_tags WHERE post_id=$1`, postID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM post_topics WHERE post_id=$1`, postID); err != nil {
		return err
	}
	for _, name := range tags {
		slug := slugify(name)
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO tags(slug,name) VALUES($1,$2) ON CONFLICT(name) DO UPDATE SET name=EXCLUDED.name RETURNING id`, slug, name).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO post_tags(post_id,tag_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, postID, id); err != nil {
			return err
		}
	}
	for _, name := range topics {
		slug := slugify(name)
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO topics(slug,name) VALUES($1,$2) ON CONFLICT(name) DO UPDATE SET name=EXCLUDED.name RETURNING id`, slug, name).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO post_topics(post_id,topic_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, postID, id); err != nil {
			return err
		}
	}
	return nil
}
func uniqueNames(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] && len(value) <= 80 {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}
func slugify(value string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) && r <= unicode.MaxASCII || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	result := strings.Trim(b.String(), "-")
	if result != "" {
		return result
	}
	sum := sha256.Sum256([]byte(value))
	return "item-" + hex.EncodeToString(sum[:6])
}
