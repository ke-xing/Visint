# ICIT · 中心网站与内容发布平台

主站保留中心标识、蓝色导航和栏目结构。新闻、人员介绍和栏目长文以语义化网页展示；Word、Markdown 和 PDF 只作为**导入源**，不是访客端的展示协议。

| 责任 | 位置 |
|---|---|
| 公开页面、响应式布局、栏目导航 | `pages/`、`components/`、`utils/navigation.js` |
| 网页正文的显示和排版 | `components/PublishedBody.vue`、`assets/css/publications.css` |
| 管理工作台、记录表单、所见即所得正文编辑 | `admin/` |
| 媒体、文档导入、正文净化、修订冲突检查 | `backend/api/` |
| 结构化数据、内容历史和显式数据库迁移 | `backend/model/`、`backend/migrations/` |
| 部署示例、备份与恢复 | `ops/`、`OPERATIONS.md` |

## 运维交接入口

- **只想找到服务器上准备好的版本**：看 `docs/RELEASE.md`（源码、构建物、版本、校验、重建）。
- **准备切换或需要退回旧站**：按 `docs/CUTOVER.md` 中的检查单逐项执行。未经批准不要切换；不要直接把只读预览入口挂到正式域名。
- **日常内容维护、环境变量和备份脚本**：看 `OPERATIONS.md`。

## 发布模型

正文由稳定的栏目名或业务记录 ID 标识，而非服务器文件路径。公开读取接口为 `GET /backend/content?key=news/6`。登录后的发布请求携带 `key`、`html`、`revision`；服务器净化 HTML 后以事务更新 PostgreSQL，并保留上一版。编辑遇到 `409` 表示有新版本，不会以旧值覆盖。

管理员可以直接编排段落、标题、列表和站内图片，也可导入文件。DOCX 的正文、常见标题、文本样式、表格和内嵌常见位图转换成网页；PDF 目前只提取可复制的文本，不做 OCR 或复杂版式复刻。复杂文档要做编辑校对。上传原件与发布内容分开，前端不加载 Office 或 Markdown 解析库。

## 首次运行 / 从旧版迁移

1. 在隔离环境准备 PostgreSQL 和媒体副本。`cd backend`，设置 `DATABASE_URL` 等变量（见 `OPERATIONS.md`），执行 `go run . migrate`。
2. **旧站升级**：把媒体副本置于当前工作目录 `public/` 下，执行 `go run . import-content`。导入器按数据库中未删除记录及栏目清单读取源文件，提取图片、保存网页正文；重复运行不覆盖已经编辑的版本。纯新站无需此命令。部署环境需要 `pdftotext` 才能导入 PDF。
3. 抽查栏目长文、带图新闻、表格、人员信息，核对有效记录数、正文非空率和图片可达率。未通过验收时不要切换旧站。
4. 运行 Go 服务，再通过 `corepack pnpm install --frozen-lockfile && corepack pnpm build` 构建主站。前后端及管理端通过同一 HTTPS 入口提供服务。只读预览不签发管理会话。

## 验证与回退

运行 `cd backend && go test ./... && go vet ./...`。`tests/recovery-smoke.cjs` 用模拟 API 检查公开路由、正文渲染和管理流程，并禁止正文页回退到源文档请求。真实升级应另外在数据副本上验收。

Git 只使用 `master` 和版本标签。旧版源码可从 `v1.1.0`（恢复基线）和 `v2.0.0-rc.6` 查询，不另留复制工程。升级前请备份数据库与媒体；不能以回退 Git 提交代替回退数据。
