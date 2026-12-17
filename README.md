# 旁枝 · Side Notes

个人博客与数字花园。前台和管理界面使用 Next.js/Vinext，API 使用 Go，主数据存储在 PostgreSQL，生产入口由 Caddy 提供自动 HTTPS。访客无需账号；只有 `/admin/login` 后的管理功能需要登录。

## 当前实现

- 首页、专题、关键词搜索、个人介绍和文章详情页
- 文章级在线 BGM 播放器
- 完整 Admin：文章 CRUD、草稿/定时发布、Markdown、版本恢复、专题标签、媒体库和个人资料
- Argon2id 密码、服务端 Session、CSRF、登录限流、可选 TOTP 两步验证
- 图片、音频、视频上传，以及文章级在线/上传 BGM
- 知识图谱、写作时间线、RSS、robots.txt、动态 sitemap 和社交分享卡片
- Go 健康检查、全文搜索、公开读取 API 和完整管理 API
- PostgreSQL 文章、专题、标签、媒体、修订与 Session 表结构
- Markdown 服务端渲染及 HTML 白名单清洗
- Docker Compose、Caddy 和生产环境变量模板

## 在另一台电脑继续开发

完整新版位于 `codex/fullstack-blog` 分支；仓库默认的 `master` 分支保留旧版 GitHub Pages 站点。

```bash
git clone --branch codex/fullstack-blog git@github.com:spln13/spln13.github.io.git sidenotes
cd sidenotes
npm ci
npm run dev
```

没有配置 GitHub SSH 时，可将克隆地址换成 `https://github.com/spln13/spln13.github.io.git`。

本地前端需要 Node.js 22.13.0 或更新版本；开发 Go API 需要 Go 1.23 或更新版本以及 PostgreSQL。使用容器部署则需要 Docker 和 Docker Compose v2。只启动前端时可以预览随代码保存的旧站内容；完整后台需要同时运行 API 和数据库。

`.env.example` 只包含配置占位符，可以提交；实际 `.env`、上传媒体、数据库数据和备份不在 Git 中。换电脑后按下方步骤重新配置；若以后迁移已经部署的站点，需要另外恢复数据库和媒体备份，不能只克隆代码。

## 本地前端

```bash
npm ci
npm run dev
```

## Go API

API 使用参数化查询，不拼接用户输入。启动时会按顺序自动执行 `backend/migrations` 中尚未执行的迁移。

```bash
cd backend
go mod tidy
DATABASE_URL='postgres://sidenotes:password@localhost:5432/sidenotes?sslmode=disable' \
ADMIN_INITIAL_EMAIL='you@example.com' \
ADMIN_INITIAL_PASSWORD='use-a-long-unique-password' \
APP_SECRET='use-at-least-32-random-characters' \
COOKIE_SECURE=false go run ./cmd/server
```

初始管理员只会在数据库中没有管理员时创建。首次登录后请在 Admin 的“安全”页修改密码并启用 TOTP。生产环境不要使用示例密钥。

## 生产部署

复制 `.env.example` 为 `.env`，填写域名与随机密钥，然后执行：

```bash
docker compose up -d --build
docker compose --profile tools run --rm import-legacy
```

第二条命令会幂等地把旧站的 9 篇文章导入 PostgreSQL。数据库和 API 只存在于 Docker 内部网络，公网仅开放 Caddy 的 80/443；媒体文件位于持久化卷。

## 备份

```bash
./scripts/backup.sh
```

备份包含 PostgreSQL 自定义格式 dump 和媒体目录。部署服务器后建议用 systemd timer 每天执行，并把 `backups/` 同步到另一台机器或对象存储。

## 上线前检查

```bash
npm run lint
npm run build
cd backend && go test ./...
```
