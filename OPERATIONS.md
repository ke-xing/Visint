# Visint 运行与内容管理

`master` 的恢复基线是 `f141e56`。官网仍使用 Nuxt，管理端为同源静态页面，后端为单一 Go 服务。这里的更新不要求线上立即切换。

## 首次在测试环境运行

1. 使用独立 PostgreSQL 数据库和 `backend/public/` 媒体目录。设置 `DATABASE_URL`，并注入 `ADMIN_USERNAME`、`ADMIN_PASSWORD`（至少 12 字符）、`ADMIN_SESSION_SECRET`（至少 32 字符）。不要把真实配置写入仓库。首次迁移须有 DDL 权限；运行账号只需应用所需的表、序列权限和触发器写历史表的权限。
2. `cd backend && go run . migrate`。迁移有事务、互斥锁、版本表，可重复执行。已有数据库先在副本核对表名和字段；初始迁移不会替你修正已有表的字段漂移。之后 `go run .`：只校验版本，不自动建表，默认只监听 `127.0.0.1:3001`。如需直接提供 TLS，设置 `LISTEN_ADDR`、`TLS_CERT_FILE` 和 `TLS_KEY_FILE`。
3. 回到根目录：`corepack pnpm install --frozen-lockfile && corepack pnpm build`，再用 `NITRO_HOST=127.0.0.1 node .output/server/index.mjs` 运行官网。将 `admin/` 的内容复制到静态根的 `myhome/`。按 `ops/nginx-location.conf.example` 配置同源 HTTPS。登录依赖 Secure HttpOnly Cookie，管理写请求使用 `X-Visint-Request: admin`，不可给任意源授予跨域权限。旧管理端不能和新后端混搭。

## 管理员操作

- **新闻正文**：直接点击“编辑网页正文”，或在记录旁上传 DOCX / 可复制文本的 PDF。导入在服务端完成，成功后才替换发布版本；公开页面不嵌入原文件。复杂排版请导入后校对，扫描 PDF 请先 OCR。旧库升级须在数据库和媒体副本内执行 `go run . import-content`。
- **图片**：普通上传支持一次选择多张 JPEG、PNG、GIF、WebP；逐个上传、分别显示结果，一个文件失败不撤销已成功的文件。同目录同名会替换。替换头像时，新文件的实际格式要与原目标后缀一致。SVG、脚本及可执行文件没有因为“兼容性”而开放。
- **栏目长文**：日常编辑在网页正文编辑器中完成，可设置标题、段落、列表、加粗或插入站内图片。批量替换可导入 `.md/.markdown/.txt/.csv/.tsv`，检查后再发布。支持 UTF-8、带 BOM 的 UTF-16、GB18030/GBK 及 Windows 换行。CSV/TSV 按文本导入，不会自动改写业务记录。已发布正文及旧版本分别位于 `visint_publications` 和 `visint_publication_history`。
- **失败的写入**：媒体和 Markdown 替换使用临时文件和原子改名；不完整的上传不会先清空旧文件。批量上传不是跨文件事务。若出现“已保存但未关联”，请在原新闻上重试。

| 环境变量 | 默认（每个文件） | 可配置范围 |
|---|---:|---:|
| `IMAGE_LIMIT_MIB` | 64 MiB | 1–256 MiB |
| `DOCUMENT_LIMIT_MIB` | 128 MiB | 1–512 MiB |
| `TEXT_LIMIT_MIB` | 8 MiB（UTF-8） | 1–32 MiB |

Go HTTP 请求上限 = `max(图片, 文档, 2 × 文本) + 1 MiB`，管理端在登录后读取服务端实际策略。调整配置后重启 Go，并同步调整反向代理的 `client_max_body_size` 及上游网关限制，否则可能由代理直接返回 413。不要直接放开无限制上传；应按磁盘容量和可接受并发配置。当前为普通 multipart，不支持断点续传、病毒扫描或离线转码。

## 数据与恢复

- `visint_content_history` 随八类内容表的写入在同一事务记录修改前后值（新闻仅更新阅读数除外），便于 DBA 按 `entity, record_id, revision_id` 查阅。`database_actor` 是数据库账号，**不是**编辑人员身份。此表不公开，不包含媒体文件的旧版本；暂不提供一键回滚按钮，应定期按隐私与容量要求清理历史。
- 使用与服务器版本兼容的 PostgreSQL 命令行工具。停掉**所有**写入者（包括会更新新闻阅读数的官网后端）后，以标准 libpq 配置连接，运行 `WRITERS_STOPPED=yes PGDATABASE=... MEDIA_DIR=... BACKUP_DIR=... ./ops/backup.sh`。它将数据库自定义格式转储、媒体归档和 SHA-256 清单放进同一个权限受限的目录。归档未加密，复制到受管加密存储；角色、密钥、证书另行备份。
- 在隔离环境，设置 `NEW_DB`、`NEW_MEDIA` 并运行 `./ops/restore-new.sh /path/to/trusted-backup`。只接受可信来源的备份；脚本校验清单，创建新库和新目录，不覆盖旧库。失败时可能留下新目标，人工核对后清理。抽查新闻、文档、图片、内容修订和管理写操作，再决定是否切换。**不要**直接在生产库验证恢复。

## 验证命令

`cd backend && go test ./... && go vet ./...`。若要实际验证建表、重复迁移和修订记录，单独提供一个空测试库：`VISINT_EMPTY_TEST_DB=... go test -count=1 ./migrations`。官网冒烟测试见 README；设置 `SNAPSHOT_DIR` 可输出每个页面的截图。新增管理端控件属于预期差异；官网用相同浏览器、视口、测试数据和渲染条件比较。模拟测试不能替代真实生产内容和大文件网络验收。
