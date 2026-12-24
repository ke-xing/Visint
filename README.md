# Visint / ICIT 源码恢复备份

**重构分支使用说明：** 本分支保留恢复版的官网视觉与路由，但已改变服务启动、数据库迁移和管理端写接口。请按 `OPERATIONS.md` 运行；以下为恢复基线的来源说明，旧版启动方式不要用于本分支。

**这是恢复版，不是生产源码的原样归档，也不是可独立还原生产数据的整机备份。** 分支 `backup/production-recovery-20261224` 从官网提交 `bf64f9d` 建立，没有部署步骤会自动连接生产服务器。

| 目录 | 来源及边界 |
| --- | --- |
| `pages/`、`components/`、`plugins/` 等 | 原 Nuxt 官网源码，依据本地生产客户端入口 `CSZ95SV4.js` 及其实际引用的页面代码块校正。生产构建 ID：`88e34439-556f-4773-9b8c-b20dee092890`，时间：2024-12-10 09:24:02 UTC。共 24 条页面路由。 |
| `public/header/`、`public/favicon.ico` | 从部署快照保留的界面资源。不包括数据库内容、人员照片、新闻或上传目录。 |
| `backend/` | 从服务器快照恢复的 Go/Fiber/GORM 源码和测试。数据库连接改为必填环境变量，五处图库目录改为相对工作目录；未改变生产服务器。 |
| `admin/` | **重写**的独立静态管理端，不是生产 Nuxt 管理端原工程。以已知 `/myhome/...` 路径、Go 路由和字段为依据，提供登录、八类记录的增删改查、图片、Markdown 与 DOCX 管理；没有重现原管理端的视觉设计。 |

官网重写部分包括 `/PageIndex` 的文档预览入口、新闻 DOCX 详情、项目/毕业生/竞赛/教学奖励的表格以及科研支撑图库。首页新闻排序、轮播链接、教师排序、科研奖励、页脚和接口前缀也做了修正。`/PageIndex` 无文档时显示空状态。尚未逐页和生产做像素对比。

## 在隔离环境启动

1. **官网**：使用 Node 22 和 pnpm 9.15.9。在根目录运行 `corepack pnpm install --frozen-lockfile`、`corepack pnpm build`，然后 `node .output/server/index.mjs`。浏览器默认访问同源 `/backend`，也可用 `NUXT_PUBLIC_API_BASE` 指定测试 API。不提供后端时数据页无法显示真实内容。
2. **后端**：需要 PostgreSQL、Go 1.23.2 或兼容版本，以及 HTTPS 证书。进入 `backend/`，从本地秘密管理工具注入 `DATABASE_URL`、`ADMIN_USERNAME`、`ADMIN_PASSWORD`（至少 12 字符）、`ADMIN_SESSION_SECRET`（至少 32 字符），运行 `go test ./...`，再运行 `go run .`。**首次启动会自动迁移表，请只指向专用测试库。** 原部署的证书路径和监听端口保留在 `main.go`；测试部署需提供自己的证书。资源读写相对于 `backend/public/`，需单独准备测试目录和素材。部分旧数据或 Go 返回的资源 URL 仍指向原域名；如需离线演练，请使用模拟数据或在隔离环境改写为测试地址。
3. **管理端**：将 `admin/` 的内容复制到测试站点静态根目录的 `myhome/` 下，**以同源 HTTPS** 提供服务。`/myhome/admin.js` 应返回 JavaScript；其他不存在的 `/myhome/...` 路径回退到 `/myhome/index.html`。如需独立登录入口，让 `/login` 也返回该 HTML。将 `/backend/` 转发到 **测试** Go 服务，保留路径前缀；其余路径转发到官网。管理端不将密码或返回的令牌写入浏览器存储，写请求依赖后端的 HttpOnly Cookie。

## 验证

- 后端单元测试：`cd backend && go test ./...`。
- 浏览器冒烟测试：先在根目录构建，然后 `NITRO_HOST=127.0.0.1 NITRO_PORT=18473 node .output/server/index.mjs`。另一个终端设置 `PLAYWRIGHT_MODULE` 为本地 `playwright-core` 模块路径、`CHROME_BIN` 为 Chrome 可执行文件路径，运行 `node tests/recovery-smoke.cjs`。脚本拦截 API，用模拟数据检查官网路由和管理端登录、新增项目，不读取账户、不操作真实数据库。
- 构建和模拟测试不代替真实数据库、上传文件、证书、权限及反向代理联调。生产数据库、密钥、会话、服务器配置及原始上传资料均不在 Git 中；这些应加密、限权并单独备份。
