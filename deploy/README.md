# 玖夜网盘（下载站）上线部署说明

本说明面向“教程网站 → 下载站首页 → 匿名下载软件”的使用场景，包含访问统计
（客户来源、IP 地址、位置、访问时间、每日访问量）的启用步骤与上线检查清单。

## 1. 发布包内容

- `filebrowser-zh.exe`：已内嵌前端资源与离线 IP 地理位置库（ip2region）的单文件程序
- `config.example.yaml`：生产配置模板，复制为 `config.yaml` 后修改
- `nginx.conf.example`：HTTPS 反向代理示例
- `LICENSE` / `THIRD_PARTY_NOTICES.md`：开源许可与第三方声明

## 2. 快速启动

1. 复制 `config.example.yaml` 为 `config.yaml`。
2. 修改关键配置：
   - `server.sources[0].path`：真实软件目录（如 `D:/software`），`name` 为展示名称
   - `auth.methods.password.adminPassword`：设置 12 位以上强密码，或使用环境变量
     `FILEBROWSER_ADMIN_PASSWORD`（`adminPassword: "${FILEBROWSER_ADMIN_PASSWORD}"`）
   - `http.externalUrl` 与 `http.listen` / `http.trustedProxies`：按实际域名与反向代理配置
3. 启动：
   ```powershell
   .\filebrowser-zh.exe -c config.yaml
   ```
   默认监听 `127.0.0.1:8080`。首次启动会自动初始化数据库并在软件目录建立索引。
4. 浏览器访问 `http://127.0.0.1:8080/login`，用管理员账号登录。

## 3. 设置公开下载首页

匿名访客不应看到登录页，而是直接看到下载站首页：

1. 管理员登录后，在左侧「分享」中新建分享：
   - 来源选择配置的软件目录，路径填 `/`（整个根目录）
   - 标题可填「玖夜网盘 - 软件下载」
   - **不要**勾选「禁止匿名访问」，保持「允许下载」开启
   - 保存后复制生成的分享链接中的 hash（形如 `/public/share/<hash>` 中的 `<hash>`）
2. 把 hash 填入 `config.yaml`：
   ```yaml
   frontend:
     publicShareHash: "<hash>"
   ```
> 注意：公开分享记录在 `filebrowser.sqlite` 中，并绑定创建时的软件目录路径。更换服务器或修改 `server.sources[].path` 后，如分享页提示不存在，请重新创建分享并把新的 hash 填回 `publicShareHash`。

3. 重启程序。之后匿名访问 `https://你的域名/` 会自动跳转到
   `/public/share/<hash>`（保留 query 参数，如 `?from=xxx`）。

教程网站上的链接可以写成：

- `https://你的域名/`（来源统计自动取 Referer 域名）
- `https://你的域名/?from=教程站名称`（来源显示为 `教程站名称`，推荐，避免部分浏览器/App 去掉了 Referer）

## 4. 访问统计功能说明

所有统计均为服务端记录，无需引入第三方统计脚本：

- **客户来源**：优先取 URL 参数 `from` / `utm_source` / `ref` / `src`；否则取 `Referer`
  域名；无来源记为「直接访问」；同站跳转记为「站内访问」。
- **IP 地址**：通过 `http.trustProxyHeaders: true` + `http.trustedProxies` 安全读取
  反向代理传入的真实客户端 IP（未配置可信代理时，只记录直连 IP，防止伪造）。
- **位置**：使用内置 ip2region 离线库解析为「国家 省份 城市 运营商」；内网/本机分别显示
  「内网」「本机」。离线库不覆盖 IPv6 公网地址，IPv6 访客位置显示为「未知」。
- **访问时间**：按服务器本地时间记录，明细可筛选、分页并导出 CSV。
- **每日访问量**：按天统计 PV（访问次数）、UV（按 IP 去重访客数）和下载次数；
  首页/分享页 HTML 加载计为访问，公开分享下载接口成功响应计为下载。
  常见搜索引擎爬虫与脚本 UA 不计入统计。
- **管理入口**：管理员登录 →「设置」→「系统与管理」→「访问统计」（或直接访问 `/stats`）。
- **配置项**（`config.yaml` 的 `stats` 段）：
  - `disabled`：是否关闭统计
  - `retentionDays`：明细保留天数（默认 180，负数表示永久保留）
  - `flushIntervalSeconds` / `maxBufferSize`：批量落库参数
  - `geoipDbPath`：可选自定义 `ip2region_v4.xdb` 路径，留空使用内置库

> 提示：若教程站的链接使用 `https://` 而我们只提供 `http://`，浏览器发送 Referer 时
> 通常会带来源；但部分 App 内置浏览器会剥离 Referer，此时请使用 `?from=教程站名称`。

## 5. HTTPS 与反向代理

生产环境必须使用 HTTPS（否则管理员密码、Cookie 与下载内容明文传输）：

1. 参考 `nginx.conf.example` 配置 Nginx/Caddy，证书可用 Let's Encrypt 或云厂商证书。
2. `config.yaml` 中设置 `http.listen: "127.0.0.1"`、`http.trustProxyHeaders: true`、
   `http.trustedProxies: ["127.0.0.1", "::1"]`。
3. 防火墙只开放 80/443，不对外暴露 8080。
4. 管理后台建议额外限制来源 IP（如 Nginx 对 `/api/stats`、`/login`、`/settings`、`/tools` 做白名单），
   并关闭注册（`signup: false`，默认已关闭）。

## 6. 运行维护

- **开机自启/守护**：Windows 可用 NSSM 注册为服务；Linux 可用 systemd；
  异常退出自动重启。日志建议输出到 stdout 由服务管理器轮转（生产日志级别使用
  `info|warning|error`，不要开 `debug`）。
- **备份**：每日备份 `filebrowser.sqlite`（及 `-wal`/`-shm`，建议停服或用
  `sqlite3 filebrowser.sqlite ".backup backup.sqlite"`），备份文件放到异机/对象存储。
- **升级**：替换 `filebrowser-zh.exe` 前先备份数据库与 `config.yaml`；数据库 schema 会自动迁移
  （新增 `visit_stats` 表）。升级前可在测试环境验证首页分享与统计页。
- **清理发布目录**：不要将日志、截图、测试脚本、旧版 exe 或含明文密码的脚本打进发布包。

## 7. 上线前检查清单

- [ ] 已修改默认管理员密码（≥12 位）且未提交到公开仓库
- [ ] 全站通过 HTTPS 访问，8080 端口未对公网开放
- [ ] `http.trustedProxies` 仅包含实际反向代理地址，统计页能显示真实公网 IP 与位置
- [ ] 匿名访问首页自动进入公开下载分享，能正常浏览目录、下载文件、无管理入口
- [ ] 教程站链接带 `?from=教程站名称`（或确认 Referer 能正常传递）
- [ ] 管理后台 `/stats` 可查看来访来源、IP、位置、时间、每日 PV/UV/下载量并可导出 CSV
- [ ] `server.logging` 为 `info|warning|error`（无 debug）
- [ ] 已配置数据库定时备份与进程守护/自启
- [ ] 已保留 `LICENSE`、`THIRD_PARTY_NOTICES.md` 与修改说明

## 8. 从源码构建（Windows）

需要 Node.js 22+ 与 Go 1.27+（或使用 `runtime/go-toolchain` 中的 Go）：

```powershell
powershell -ExecutionPolicy Bypass -File deploy\build-windows.ps1
```

产物位于 `dist/`，包含 exe、配置模板、部署文档与许可文件。
