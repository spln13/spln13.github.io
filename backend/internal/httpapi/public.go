package httpapi

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type taxonomyItem struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Count       int    `json:"count"`
}
type siteSettings struct {
	SiteTitle       string `json:"siteTitle"`
	SiteDescription string `json:"siteDescription"`
	AuthorName      string `json:"authorName"`
	AuthorBio       string `json:"authorBio"`
	AuthorLocation  string `json:"authorLocation"`
	GitHubURL       string `json:"githubUrl"`
}

func (a *API) listTopics(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT c.id,c.slug,c.name,c.description,COUNT(p.id) FILTER(WHERE `+publicPostsWhere+`) FROM topics c LEFT JOIN post_topics pc ON pc.topic_id=c.id LEFT JOIN posts p ON p.id=pc.post_id GROUP BY c.id ORDER BY c.name`)
	if err != nil {
		writeError(w, 500, "could not load topics")
		return
	}
	defer rows.Close()
	items := []taxonomyItem{}
	for rows.Next() {
		var item taxonomyItem
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Description, &item.Count); err != nil {
			writeError(w, 500, "could not read topics")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (a *API) listTags(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT t.id,t.slug,t.name,COUNT(p.id) FILTER(WHERE `+publicPostsWhere+`) FROM tags t LEFT JOIN post_tags pt ON pt.tag_id=t.id LEFT JOIN posts p ON p.id=pt.post_id GROUP BY t.id ORDER BY t.name`)
	if err != nil {
		writeError(w, 500, "could not load tags")
		return
	}
	defer rows.Close()
	items := []taxonomyItem{}
	for rows.Next() {
		var item taxonomyItem
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Count); err != nil {
			writeError(w, 500, "could not read tags")
			return
		}
		items = append(items, item)
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a *API) knowledgeGraph(w http.ResponseWriter, r *http.Request) {
	type node struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Kind  string `json:"kind"`
		Slug  string `json:"slug"`
	}
	type edge struct {
		Source string `json:"source"`
		Target string `json:"target"`
		Kind   string `json:"kind"`
	}
	nodes := []node{}
	edges := []edge{}
	rows, err := a.db.Query(r.Context(), `SELECT id,slug,title FROM posts p WHERE `+publicPostsWhere+` ORDER BY COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC`)
	if err != nil {
		writeError(w, 500, "could not load graph")
		return
	}
	for rows.Next() {
		var id int64
		var slug, title string
		if err := rows.Scan(&id, &slug, &title); err != nil {
			rows.Close()
			writeError(w, 500, "could not read graph")
			return
		}
		nodes = append(nodes, node{fmt.Sprintf("post:%d", id), title, "post", slug})
	}
	rows.Close()
	rows, err = a.db.Query(r.Context(), `SELECT t.id,t.slug,t.name,p.id FROM tags t JOIN post_tags pt ON pt.tag_id=t.id JOIN posts p ON p.id=pt.post_id WHERE `+publicPostsWhere)
	if err != nil {
		writeError(w, 500, "could not load graph")
		return
	}
	seen := map[int64]bool{}
	for rows.Next() {
		var id, postID int64
		var slug, name string
		if err := rows.Scan(&id, &slug, &name, &postID); err != nil {
			rows.Close()
			writeError(w, 500, "could not read graph")
			return
		}
		if !seen[id] {
			nodes = append(nodes, node{fmt.Sprintf("tag:%d", id), name, "tag", slug})
			seen[id] = true
		}
		edges = append(edges, edge{fmt.Sprintf("post:%d", postID), fmt.Sprintf("tag:%d", id), "tagged"})
	}
	rows.Close()
	rows, err = a.db.Query(r.Context(), `SELECT c.id,c.slug,c.name,p.id FROM topics c JOIN post_topics pc ON pc.topic_id=c.id JOIN posts p ON p.id=pc.post_id WHERE `+publicPostsWhere)
	if err != nil {
		writeError(w, 500, "could not load graph")
		return
	}
	seen = map[int64]bool{}
	for rows.Next() {
		var id, postID int64
		var slug, name string
		if err := rows.Scan(&id, &slug, &name, &postID); err != nil {
			rows.Close()
			writeError(w, 500, "could not read graph")
			return
		}
		if !seen[id] {
			nodes = append(nodes, node{fmt.Sprintf("topic:%d", id), name, "topic", slug})
			seen[id] = true
		}
		edges = append(edges, edge{fmt.Sprintf("post:%d", postID), fmt.Sprintf("topic:%d", id), "collected"})
	}
	rows.Close()
	writeJSON(w, 200, map[string]any{"nodes": nodes, "edges": edges})
}

func (a *API) timeline(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT p.slug,p.title,p.summary,COALESCE(p.published_at,p.scheduled_at,p.created_at),ARRAY(SELECT c.name FROM topics c JOIN post_topics pc ON pc.topic_id=c.id WHERE pc.post_id=p.id ORDER BY c.name) FROM posts p WHERE `+publicPostsWhere+` ORDER BY COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC`)
	if err != nil {
		writeError(w, 500, "could not load timeline")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var slug, title, summary string
		var date time.Time
		var topics []string
		if err := rows.Scan(&slug, &title, &summary, &date, &topics); err != nil {
			writeError(w, 500, "could not read timeline")
			return
		}
		items = append(items, map[string]any{"slug": slug, "title": title, "summary": summary, "date": date, "topics": topics})
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (a *API) readSettings(r *http.Request) (siteSettings, error) {
	var s siteSettings
	err := a.db.QueryRow(r.Context(), `SELECT site_title,site_description,author_name,author_bio,author_location,github_url FROM site_settings WHERE singleton=true`).Scan(&s.SiteTitle, &s.SiteDescription, &s.AuthorName, &s.AuthorBio, &s.AuthorLocation, &s.GitHubURL)
	return s, err
}
func (a *API) publicSettings(w http.ResponseWriter, r *http.Request) {
	s, err := a.readSettings(r)
	if err != nil {
		writeError(w, 500, "could not load settings")
		return
	}
	writeJSON(w, 200, s)
}
func (a *API) updateSettings(w http.ResponseWriter, r *http.Request) {
	var s siteSettings
	if !decodeJSON(w, r, &s) {
		return
	}
	s.SiteTitle = strings.TrimSpace(s.SiteTitle)
	s.AuthorName = strings.TrimSpace(s.AuthorName)
	if s.SiteTitle == "" || s.AuthorName == "" {
		writeError(w, 400, "site title and author name are required")
		return
	}
	_, err := a.db.Exec(r.Context(), `INSERT INTO site_settings(singleton,site_title,site_description,author_name,author_bio,author_location,github_url) VALUES(true,$1,$2,$3,$4,$5,$6) ON CONFLICT(singleton) DO UPDATE SET site_title=EXCLUDED.site_title,site_description=EXCLUDED.site_description,author_name=EXCLUDED.author_name,author_bio=EXCLUDED.author_bio,author_location=EXCLUDED.author_location,github_url=EXCLUDED.github_url,updated_at=now()`, s.SiteTitle, s.SiteDescription, s.AuthorName, s.AuthorBio, s.AuthorLocation, s.GitHubURL)
	if err != nil {
		writeError(w, 500, "could not save settings")
		return
	}
	w.WriteHeader(204)
}

func (a *API) replaceTopics(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Items []struct {
			Slug        string `json:"slug"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"items"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		writeError(w, 500, "could not save topics")
		return
	}
	defer tx.Rollback(r.Context())
	for _, item := range input.Items {
		item.Name = strings.TrimSpace(item.Name)
		if item.Name == "" {
			continue
		}
		if item.Slug == "" {
			item.Slug = slugify(item.Name)
		}
		if !validSlug.MatchString(item.Slug) {
			writeError(w, 400, "invalid topic slug")
			return
		}
		if _, err = tx.Exec(r.Context(), `INSERT INTO topics(slug,name,description) VALUES($1,$2,$3) ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name,description=EXCLUDED.description`, item.Slug, item.Name, item.Description); err != nil {
			writeError(w, 409, "could not save topics")
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, 500, "could not save topics")
		return
	}
	w.WriteHeader(204)
}

func (a *API) deleteTopic(w http.ResponseWriter, r *http.Request) { deleteTaxonomy(a, w, r, "topics") }
func (a *API) deleteTag(w http.ResponseWriter, r *http.Request)   { deleteTaxonomy(a, w, r, "tags") }
func deleteTaxonomy(a *API, w http.ResponseWriter, r *http.Request, table string) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid taxonomy id")
		return
	}
	query := `DELETE FROM ` + table + ` WHERE id=$1`
	result, err := a.db.Exec(r.Context(), query, id)
	if err != nil {
		writeError(w, 500, "could not delete item")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, 404, "item not found")
		return
	}
	w.WriteHeader(204)
}
func (a *API) updateTag(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid tag id")
		return
	}
	var input struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	if input.Name == "" || !validSlug.MatchString(input.Slug) {
		writeError(w, 400, "valid tag name and slug are required")
		return
	}
	result, err := a.db.Exec(r.Context(), `UPDATE tags SET name=$1,slug=$2 WHERE id=$3`, input.Name, input.Slug, id)
	if err != nil {
		writeError(w, 409, "could not update tag")
		return
	}
	if result.RowsAffected() == 0 {
		writeError(w, 404, "tag not found")
		return
	}
	w.WriteHeader(204)
}

type rss struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}
type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}
type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (a *API) rssFeed(w http.ResponseWriter, r *http.Request) {
	base := normalizedBaseURL(a.config.PublicBaseURL)
	if base == "" {
		base = "http://localhost:3000"
	}
	settings, err := a.readSettings(r)
	if err != nil {
		writeError(w, 500, "could not load feed")
		return
	}
	rows, err := a.db.Query(r.Context(), `SELECT p.slug,p.title,p.summary,COALESCE(p.published_at,p.scheduled_at,p.created_at) FROM posts p WHERE `+publicPostsWhere+` ORDER BY COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC LIMIT 50`)
	if err != nil {
		writeError(w, 500, "could not load feed")
		return
	}
	defer rows.Close()
	feed := rss{Version: "2.0", Channel: rssChannel{Title: settings.SiteTitle, Link: base, Description: settings.SiteDescription, Language: "zh-CN"}}
	for rows.Next() {
		var slug, title, summary string
		var date time.Time
		if err := rows.Scan(&slug, &title, &summary, &date); err != nil {
			writeError(w, 500, "could not read feed")
			return
		}
		link := base + "/posts/" + slug
		feed.Channel.Items = append(feed.Channel.Items, rssItem{title, link, link, summary, date.Format(time.RFC1123Z)})
	}
	output, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		writeError(w, 500, "could not create feed")
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.WriteHeader(200)
	_, _ = w.Write(append([]byte(xml.Header), output...))
}
