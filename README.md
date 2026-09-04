# 旁枝 · Side Notes

个人博客与数字花园。前台和管理界面使用 Next.js/Vinext，API 使用 Go，主数据存储在 PostgreSQL，生产入口由 Caddy 提供自动 HTTPS。

## 当前实现

- 首页、专题、关键词搜索、个人介绍和文章详情页
- 文章级在线 BGM 播放器
- Admin 总览及快速草稿界面
- Go 健康检查、文章列表/搜索、文章详情和受保护的文章创建 API
- PostgreSQL 文章、专题、标签、媒体、修订与 Session 表结构
- Markdown 服务端渲染及 HTML 白名单清洗
- Docker Compose、Caddy 和生产环境变量模板

## 本地前端

```bash
npm install
npm run dev
```

## Go API

API 使用参数化查询，不拼接用户输入。首次启动数据库时会自动执行 `backend/migrations/001_init.sql`。

```bash
cd backend
go mod tidy
DATABASE_URL='postgres://sidenotes:password@localhost:5432/sidenotes?sslmode=disable' \
ADMIN_BOOTSTRAP_TOKEN='use-a-long-random-value' go run ./cmd/server
```

`ADMIN_BOOTSTRAP_TOKEN` 仅用于开发阶段的后台接口引导。生产管理端将使用 Argon2id 密码、服务端 Session、CSRF 防护和 TOTP，不会把该 Token 暴露给浏览器。

## 生产部署

复制 `.env.example` 为 `.env`，填写域名与随机密钥，然后执行 `docker compose up -d --build`。数据库仅存在于内部网络；公网只开放 Caddy 的 80/443。
