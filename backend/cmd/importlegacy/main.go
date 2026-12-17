package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"sidenotes/backend/internal/dbconfig"
	"sidenotes/backend/migrations"
)

type legacyPost struct {
	File, Slug, Title, Summary, Topic string
	Tags                              []string
	Date                              string
}

var legacy = []legacyPost{
	{"2023-04-03-blog-1.md", "postgraduate-exam-408", "23 考研 22408 一战 416 分经验分享", "从数学、408、英语、政治到复试的完整备考过程与个人复盘。", "成长记录", []string{"考研", "经验分享"}, "2023-04-13"},
	{"2023-10-06-blog-2.md", "ashl-paper-reading", "ASHL: Adaptive Multi-stage Distributed Training", "面向异构环境的自适应多阶段分布式深度学习训练方案。", "机器学习论文", []string{"Machine Learning", "Distributed Training"}, "2023-10-06"},
	{"2023-10-07-blog-3.md", "lottery-ticket-hypothesis", "The Lottery Ticket Hypothesis", "关于稀疏、可训练子网络和迭代剪枝的论文阅读笔记。", "机器学习论文", []string{"Machine Learning", "Paper Reading"}, "2023-10-07"},
	{"2023-10-08-blog-4.md", "golang-priority-queue", "Golang 优先队列与有序集合的实现", "以股票价格波动问题为例，对比 container/heap 与红黑树两种实现。", "工程工具", []string{"Golang", "LeetCode"}, "2023-10-08"},
	{"2023-10-15-blog-5.md", "bose-paper-reading", "BOSE: Block-Wise Federated Learning", "异构边缘设备中的分块训练、设备资源估计与轮次截止时间调整。", "机器学习论文", []string{"Machine Learning", "Federated Learning"}, "2023-10-15"},
	{"2023-10-23-blog-6.md", "rethinking-network-pruning", "Rethinking the Value of Network Pruning", "重新审视剪枝网络中继承权重、目标架构和随机初始化的价值。", "机器学习论文", []string{"Machine Learning", "Network Pruning"}, "2023-10-23"},
	{"2023-10-24-blog-7.md", "hermes-paper-reading", "Hermes Paper Reading Notes", "面向异构移动客户端的高效联邦学习框架与个性化稀疏模型。", "机器学习论文", []string{"Machine Learning", "Federated Learning"}, "2023-10-24"},
	{"2023-11-11-blog-8.md", "personalized-federated-learning", "Parameterized Knowledge Transfer for Personalized Federated Learning", "通过可训练的知识系数矩阵，在数据分布相似的客户端之间强化协作。", "机器学习论文", []string{"Machine Learning", "Paper Reading"}, "2023-11-11"},
	{"2023-12-22-blog-9.md", "generate-pdf-with-latex", "How to Generate PDF using LaTeX", "使用 LaTeX 与 BibTeX 生成包含参考文献的 PDF。", "工程工具", []string{"LaTeX", "论文写作"}, "2023-12-22"},
}

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dbconfig.URL())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		log.Fatal(err)
	}
	dir := os.Getenv("LEGACY_CONTENT_DIR")
	if dir == "" {
		dir = "/content/legacy-posts"
	}
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM))
	policy := bluemonday.UGCPolicy()
	for _, item := range legacy {
		source, err := os.ReadFile(filepath.Join(dir, item.File))
		if err != nil {
			log.Fatal(err)
		}
		var rendered bytes.Buffer
		if err = markdown.Convert(source, &rendered); err != nil {
			log.Fatal(err)
		}
		safe := policy.Sanitize(rendered.String())
		plain := strings.Join(strings.Fields(bluemonday.StrictPolicy().Sanitize(safe)), " ")
		published, err := time.Parse("2006-01-02", item.Date)
		if err != nil {
			log.Fatal(err)
		}
		tx, err := db.Begin(ctx)
		if err != nil {
			log.Fatal(err)
		}
		var postID int64
		err = tx.QueryRow(ctx, `INSERT INTO posts(slug,title,summary,markdown_source,rendered_html,plain_text,status,published_at) VALUES($1,$2,$3,$4,$5,$6,'published',$7) ON CONFLICT(slug) DO UPDATE SET title=EXCLUDED.title,summary=EXCLUDED.summary,markdown_source=EXCLUDED.markdown_source,rendered_html=EXCLUDED.rendered_html,plain_text=EXCLUDED.plain_text RETURNING id`, item.Slug, item.Title, item.Summary, string(source), safe, plain, published).Scan(&postID)
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatal(err)
		}
		var topicID int64
		err = tx.QueryRow(ctx, `INSERT INTO topics(slug,name) VALUES($1,$2) ON CONFLICT(name) DO UPDATE SET name=EXCLUDED.name RETURNING id`, simpleSlug(item.Topic), item.Topic).Scan(&topicID)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO post_topics(post_id,topic_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, postID, topicID)
		}
		for _, tag := range item.Tags {
			if err != nil {
				break
			}
			var tagID int64
			err = tx.QueryRow(ctx, `INSERT INTO tags(slug,name) VALUES($1,$2) ON CONFLICT(name) DO UPDATE SET name=EXCLUDED.name RETURNING id`, simpleSlug(tag), tag).Scan(&tagID)
			if err == nil {
				_, err = tx.Exec(ctx, `INSERT INTO post_tags(post_id,tag_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, postID, tagID)
			}
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatal(err)
		}
		if err = tx.Commit(ctx); err != nil {
			log.Fatal(err)
		}
		log.Printf("imported %s", item.Slug)
	}
}
func simpleSlug(value string) string {
	replacer := strings.NewReplacer(" ", "-", "·", "-", "/", "-")
	value = strings.ToLower(replacer.Replace(value))
	value = strings.Trim(value, "-")
	if value == "机器学习论文" {
		return "machine-learning-papers"
	}
	if value == "工程工具" {
		return "engineering-tools"
	}
	if value == "成长记录" {
		return "growth"
	}
	if value == "考研" {
		return "postgraduate-exam"
	}
	if value == "经验分享" {
		return "experience"
	}
	if value == "论文写作" {
		return "paper-writing"
	}
	return value
}
