# 未来正式切换 / 回退清单（本次不执行）

目标是让 **新应用 + 新生产数据副本** 替代旧站，不是让正式域名代理到测试环境。以下命令只在明确批准的维护窗口内，由有权限的运维人员执行。验收人、数据库负责人、执行人及回退决策人应在窗口前确定。

## 1. 窗口前：并行准备

- [ ] 在 `docs/RELEASE.md` 所述交接目录核对版本、源码和 SHA-256。准备新的生产专用 OS 用户、数据库角色、数据库、运行目录及凭据；不要复用 `preview.env`、预览管理员或预览数据库。
- [ ] 用独立目录，例如 `/srv/visint-live/releases/<版本>/{backend,site}` 放已校验的 `artifact/` 内容；`/srv/visint-live/data/public/` 放**新生产媒体副本**。运行目录是 `/srv/visint-live/data`，不是源码目录。确认 API 用户可写 `data/public/`，Nginx 用户只需读取静态 `site/`。
- [ ] 新 API 使用经核对空闲的回环端口（示例 `127.0.0.1:18581`）；**不要占用旧站的 3000、3001、3002 或预览的 18480、18481**。为新 API 准备独立 systemd 单元，将 `WorkingDirectory`、`ExecStart`、`EnvironmentFile` 指向上述新环境；进程不以 root 运行。数据库连接、管理员、会话密钥、文件大小变量见 `OPERATIONS.md`，环境文件仅限授权账号读取。安装 `pdftotext`。
- [ ] 检查磁盘能同时容纳旧环境、完整备份、新数据库和新媒体。先做一次全流程演练，记录耗时、错误及通过条件；未完成恢复演练不宣称可无损切换。
- [ ] 在受限位置记录 `nginx -T`、旧服务的实际启动方式、版本、环境文件位置及数据目录；保存**即将修改的 Nginx 文件及其所有权/权限**。不要把这些输出交到公共 Git。已观察到正式虚拟主机为 `/etc/nginx/conf.d/default.conf`；切换当天再次核验。

第 1 节准备的是独立新生产环境。示例中 `/srv/visint-live/current` 应指向 `/srv/visint-live/releases/<版本>`，**不是** `/srv/visint-releases/current`，也不是 `/srv/visint-preview/release`。静态包使用 `nginx-static-locations.conf.example`；原 `nginx-location.conf.example` 是 Node 服务模式的替代示例，不要叠加使用。若现网还有本版本源码未包含、但页面引用的自定义静态文件，应在候选环境逐项核对补齐，不要覆盖新版 `index.html`、`_nuxt/` 或 `myhome/`。

## 2. 获取最终数据，不能拿预览快照代替

1. 通知维护窗口并停止旧管理写入、上传、后台任务及其他数据库写入者；旧站新闻详情会更新阅读量，严格一致的备份窗口也要阻止该写入。根据部署实际选择短维护页或停旧 API，记录恢复命令。**未确认停写，不要执行最终备份。**
2. 以授权备份账号，设置 `PGHOST/PGPORT/PGUSER/PGDATABASE` 指向**已核对的旧生产库**，设置 `MEDIA_DIR` 指向其 `public/`、`BACKUP_DIR` 指向媒体树外的私有存储。执行 `WRITERS_STOPPED=yes ./ops/backup.sh`。另备份旧服务的部署配置、静态资源和密钥（加密、限权）。保存备份路径与校验结果。
3. 设置目标集群的连接变量、`NEW_DB`（尚不存在）、`NEW_MEDIA`（尚不存在），从可信备份执行 `./ops/restore-new.sh "$BACKUP_PATH"`。例：`NEW_MEDIA=/srv/visint-live/data/public`，其父目录须先创建。脚本不会覆盖已有目标；还原后配置目标对象所有权和运行角色权限。不要用预览库覆盖现网，不要在失败目标上反复覆盖。
4. 在**目标工作目录**运行下列命令。先通过目标凭据核对 `current_database()`、`current_user`、实例/端口和媒体绝对路径，确认都不是旧生产或预览环境。使用经批准的权限加载目标 `DATABASE_URL`，不要将 DSN 打印进日志：

   ```sh
   cd /srv/visint-live/data
   test -d public
   "$NEW_BINARY" migrate
   "$NEW_BINARY" import-content
   ```

   `NEW_BINARY` 为第 1 节已校验的 Go 二进制的绝对路径。迁移需要 DDL 权限；服务账号按职责授权。导入工具不会覆盖已编辑网页，所以最终同步应从**最新旧站备份新建干净目标**，不要在陈旧预览库上重复导入来追数据。原件缺失、导入失败或图片缺失，查明并修复后再放行。

## 3. 切换前验收

- [ ] 按 `teachers/students/awards/news/projects/compositions/teach_awards/graduas` 分表核对总数、未删除数；用清单核对原始媒体。按栏目/新闻/教师/学生/奖励核对 `visint_publications`，检查意外空正文、每个站内图片 URL、Word 表格和带图长文。2026-12-24 的预览基线是 **72 份正文**，不是未来生产数量的硬指标。
- [ ] 启动**新生产专用** API 和临时受限验收入口；确认 `/backend/news`、`/backend/content?key=section/profile`、`/news`、`/article?id=<有效ID>`、`/myhome/news` 和哈希资源正常。浏览器查看手机/桌面布局及控制台，无渲染源文档请求。
- [ ] 正式模板没有只读预览标记；匿名访问受保护的 `/backend/admin/upload-policy` 应返回 `401`。在测试副本验证登录、保存、上传、修订冲突及 413 提示；在正式候选环境只按批准范围做验证。服务运行日志、磁盘容量和数据库备份策略就绪。
- [ ] 用 `ops/nginx-static-locations.conf.example` 准备**最小路由差异**并人工审阅。旧站 `/backend` 是 HTTPS 上游、`/myhome` 是旧 Nuxt 服务；新架构是回环 HTTP API + 静态管理端 + 静态官网。不要照抄旧端口或把免密预览代理到公网。

## 4. 明确批准后再改流量

1. 同一变更中替换正式虚拟主机的主站、管理端、API 三部分，避免新旧前后端混用。保留原 TLS/证书、HTTP 跳转、`/ddocr` 服务及其他无关 location。先做 `nginx -t`；失败就恢复备份配置，不 reload。
2. 只在配置通过且回退人员在场时执行 `systemctl reload nginx`。在外网和服务器本机分别检查 HTTPS、新旧 URL、深链接、静态资源、登录 Cookie、媒体和 API。留意 4xx/5xx、延迟、数据库连接、上传和错误日志；通过验收后才开放新站写入。
3. 记录切换时间、版本、最终数据快照、验收人、新站首笔写入时间。保留旧项目、旧数据库、媒体和配置；不要当场清理。若准备期间旧站重新开放了写入，则最终备份与导入步骤须重做。

## 5. 回退时区分是否已经写入

| 状态 | 处理 |
|---|---|
| 尚未改正式流量 | 停止候选发布，旧站继续使用原库；如开了维护模式则恢复旧站。 |
| 已改流量，新站尚未产生需保留的写入 | 恢复原 Nginx 配置及旧服务，`nginx -t` 通过后 reload；核对原 `/`、`/myhome`、`/backend`、`/ddocr` 和旧库。 |
| 新站已有编辑、上传或其他需保留的写入 | **先冻结新站写入并备份新库与媒体**。按时间窗、修订历史和文件核对差异，由负责人决定回放、人工合并或保持维护；未经确认不得简单指回旧库。新网页正文不是旧 Markdown/Word 的自动逆转换。 |

回退后两侧数据都保留。仅回退 Git 或只换一个二进制，不构成数据回退。
