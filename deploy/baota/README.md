# 宝塔面板部署指南

本文按 Linux + 宝塔 Nginx + PostgreSQL + Redis 的单机部署说明编写。项目在 macOS 本机完成过隔离环境验证，尚未在真实宝塔服务器验证。先在预发布机器按本文验收，再开放业务流量。

## 运行拓扑

公网 DNS 与 HTTPS 由宝塔站点管理。Nginx 将请求反代到仅监听 127.0.0.1:8080 的 Sub2API。PostgreSQL、Redis 和应用数据目录仅供本机服务访问。若服务分机部署，应单独规划私网访问控制、TLS 和防火墙规则。

## 部署目录和权限

- 应用及静态二进制可放在 /opt/sub2api/app，由发布流程替换。
- 持久数据放在 /opt/sub2api/data，包括 config.yaml、安装锁、价格缓存及应用数据。该目录须备份。
- 建立专用 sub2api 系统用户运行程序。不要用 root 运行应用。
- 给运行用户授予数据目录读写权限。配置文件权限设为 0600，目录设为 0750。
- 数据库与 Redis 使用独立凭据，不复用面板管理员密码。

## 首次安装

1. 从仓库根目录构建。下例适用于 x86_64 Linux，aarch64 主机将 GOARCH 改为 arm64。

       pnpm --dir frontend install --frozen-lockfile
       pnpm --dir frontend run build
       (cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags embed -trimpath -o bin/sub2api-linux-amd64 ./cmd/server)

2. 将程序上传为 /opt/sub2api/app/sub2api，权限 0755。将 backend/resources/model-pricing/model_prices_and_context_window.json 放到 /opt/sub2api/app/resources/model-pricing/，确保运行账号可读。前端已嵌入，备用价表仍是外部文件。
3. 宝塔进程守护设置启动命令为上述程序，工作目录为 /opt/sub2api/app，运行用户为 sub2api。不要用 CONFIG_FILE 或 AUTO_SETUP 覆盖向导设置。配置以下环境变量。

       DATA_DIR=/opt/sub2api/data
       SERVER_HOST=127.0.0.1
       SERVER_PORT=8080

4. 为全新实例准备独立的空 PostgreSQL 数据库和 Redis。启动应用，暂不添加公网反代或复制示例配置。用 SSH 转发后，在本机浏览器访问 http://127.0.0.1:18080/ 完成向导。已有配置或安装锁的实例跳过向导。

       ssh -N -L 18080:127.0.0.1:8080 user@your-server

5. 确认 /opt/sub2api/data/config.yaml 和 .installed 均存在。停应用，备份配置，按下一节合并并重启。确认健康检查和价格初始化均成功，再接入站点。

## 应用配置

对照[宝塔示例](./config.example.yaml)和[完整示例](../config.example.yaml)逐项合并，保留向导生成的配置。替换全部 REPLACE_ 占位符。新实例若未配置 TOTP 密钥，独立生成 32 个随机字节，编码为 64 位十六进制字符串并持久保存。

- 将域名换成实际站点域名，CORS 只允许实际前端源。
- 使用长期固定且高熵的 JWT、数据库、Redis 和 TOTP 密钥，并通过安全渠道注入。轮换 JWT/TOTP 密钥可能使现有会话或已绑定的二次验证失效。
- trusted_proxies 仅填写实际反向代理的 IP/CIDR。本例 Nginx 与应用同机，使用回环地址。
- 限制出站模型供应商域名白名单，按实际渠道补齐。保持禁止私网和明文 HTTP 上游。
- 数据库与 Redis 仅绑定回环地址或受限私网，禁止直接暴露公网。
- 为数据目录配置空间告警。日志输出到标准输出时，应由 systemd/journald 或宝塔进程守护的日志设施实施轮转与容量限制。

## 宝塔站点 Nginx

先备份宝塔生成的站点配置。将 http.conf 的 map 和 upstream 段合并到 Nginx 的 http {} 作用域，每个应用只添加一次。将 site.conf 的 location / 内容合并到对应域名站点的 server {} 中。保留面板管理的 listen、证书、域名和 ACME 验证规则，不要用模板覆盖整个站点文件。确认 vsve_connection 变量名在整个 Nginx 配置里唯一。

验证并平滑加载配置：

    nginx -t
    nginx -s reload

[站点片段](./site.conf)中的 keepalive_requests 10000 默认注释。该值改善过本机 64 并发反代探测。若站点 server 已有同名指令，应合并为单条。目标机复测尾延迟和内存后再决定是否保留。

## 进程守护与升级

使用宝塔进程守护或 systemd 以专用用户启动 /opt/sub2api/app/sub2api，设置工作目录、DATA_DIR 和必要的环境变量。配置自动重启、启动顺序、资源限制及日志轮转。避免同时由两个守护器管理同一实例。

升级前备份数据库和整个持久数据目录，记录当前二进制版本与配置。先在预发布验证新版本、迁移和恢复流程，再替换二进制并重启。回滚二进制前确认数据库迁移向后兼容。不要自动回滚或删除已执行的数据库迁移。

## 备份、恢复与验收

至少备份 PostgreSQL、配置文件、安装锁和数据目录中的价格缓存与自定义覆盖文件。密钥须安全存储，备份加密并限制读取权限。上线前在独立环境实际演练恢复，不能以备份命令成功作为恢复验证。

发布验收至少确认：

1. nginx -t 成功，证书链有效，HTTP 按预期跳转 HTTPS。
2. 公网无法直连应用、数据库和 Redis 端口，应用只监听回环地址。
3. /health、登录、静态页面、用量查询和 WebSocket/SSE 经 HTTPS 反代正常。
4. 迁移记录稳定，重启后管理员、密钥、设置和价格缓存仍存在。
5. 目标价格目录与渠道供应商计费核对通过，关键模型用小额供应商测试请求验证计费。
6. 普通用户限流、并发、日志轮转、磁盘告警、备份恢复和回滚均经过目标机演练。

## 隔离复测

在仓库根目录运行[压测脚本](./bench.go)，只指向一次性实例。HTTPS 测试证书应覆盖 IP 127.0.0.1，并指定其 CA。脚本仅请求回环地址，不跟随重定向。预热 2 秒，按成功请求计算分位数，有失败时返回非零退出码。

    go run deploy/baota/bench.go -case health -port 18080 -c 4 -duration 12s
    go run deploy/baota/bench.go -case settings -port 18443 -ca /path/to/test-ca.pem -c 8 -duration 15s
    go run deploy/baota/bench.go -case usage -port 18443 -ca /path/to/test-ca.pem -c 8 -duration 90s

usage 要求测试账号有用量记录。通过环境变量 BENCH_TEST_TOKEN 提供一次性登录令牌，用后清除。普通用户限流结果单独记录。不要在生产实例运行压测。

价格初始化失败时主服务仍可启动。检查日志中的 Service initialized with、已加载模型数及远端同步结果。若出现 Pricing service initialization failed，先检查文件权限、格式及工作目录，修复后重启并复核。仅凭 /health 成功不能放行计费。

本机数据、测试边界和未放行事项见[宝塔预发布记录](../../docs/BAOTA_RELEASE_CHECK_CN.md)。
