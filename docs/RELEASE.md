# 发布交接：找到版本、校验、重建

2026-12-24 的基线：应用 `v3.0.0-rc.2`（`1b556df`）；本次交接为其追加文档/配置示例，不更换应用。GitHub 仓库为 `ke-xing/Visint`，唯一常驻分支是 `master`。部署时选**标签**，不要用会移动的分支名。

| 用途 | 服务器位置 / 入口 |
|---|---|
| 现网旧站 | `/root/visint/{front,backend,myhome}`。正式域名仍走旧配置 |
| 隔离预览 | `/srv/visint-preview`；`127.0.0.1:18480` 网页、`:18481` API，独立 PostgreSQL 的 Unix socket 在 `database-socket/`（18482） |
| 交接版本 | `/srv/visint-releases/current/` 是**交接目录指针**，不被正式 Nginx、systemd 或数据库引用 |
| 源码及说明 | 交接目录内 `source/`（固定提交的 Git 工作树）；`source/docs/CUTOVER.md` 为切换清单 |
| 免构建包 | `artifact/backend`（Linux/amd64）、`artifact/site/`（SPA 及管理端）；`VERSION`、`SHA256SUMS`；仅在对应系统上使用 |

**默认不含**真实数据库、上传目录、证书、环境变量或账号口令。正式管理端模板来自 Git 中的 `admin/`，不是预览服务器上注入了只读标记的 HTML。交接包不设置免密管理员。

### 验证交接包（只读）

```sh
cd /srv/visint-releases/current
cat VERSION
git -C source rev-parse HEAD
git -C source status --porcelain       # 预期没有输出
sha256sum --quiet -c SHA256SUMS && echo '发布包校验通过'
grep -q 'visint-preview.*readonly' artifact/site/myhome/index.html && echo '错误：不可用于正式登录页'
```

`VERSION` 记录应用标签、源码提交和交接标签。清单用于发现传输/存储变化，不替代可信来源验证。服务器源仓库无需持有 GitHub 写凭据。拉新版本应创建**新的版本目录**，不要在在用目录内 `git pull`；也不要用 `rsync --delete` 指向 `/root/visint` 或任何媒体目录。

### 从源码重建（不启动生产服务）

在独立构建目录使用 Node 22、项目指定的 pnpm 9.15.9、支持 `backend/go.mod` 的 Go 工具链。以下以 POSIX shell 为例，在仓库根目录执行：

```sh
set -eu
OUT=$(mktemp -d); export OUT
corepack pnpm install --frozen-lockfile
corepack pnpm build
(cd backend && go test ./... && go vet ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$OUT/backend" .)
mkdir -p "$OUT/site"
cp -R .output/public/. "$OUT/site/"
cp -R admin "$OUT/site/myhome"
# 当前官网采用 SPA；静态部署需要 HTML 入口，不能只复制 _nuxt/。
# 先确认 18989 空闲。确认下述 curl 成功并得到本次构建的入口后才交付。
(
  NITRO_HOST=127.0.0.1 NITRO_PORT=18989 node .output/server/index.mjs >"$OUT/shell.log" 2>&1 &
  pid=$!; trap 'kill "$pid" 2>/dev/null || true' EXIT
  curl --retry 8 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:18989/ >"$OUT/site/index.html"
  grep -q '__NUXT' "$OUT/site/index.html"
)
echo "$OUT"
```

新增版本请重新构建，并核对 HTML 引用的哈希资源均在同一包内。不要混用不同版本的 HTML、JS 和 API。数据库迁移和真实数据验收是后续的独立步骤，见 `CUTOVER.md`。
