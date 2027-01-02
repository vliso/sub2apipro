# VSVE 部署入口

- 想全程使用宝塔可视化界面时，直接按 [宝塔面板可视化部署教程](BAOTA_VISUAL_TUTORIAL.md) 操作。该教程使用 Docker、网站、文件和浏览器页面完成安装、反代、验收、更新与回滚，不要求打开终端。
- 宝塔面板使用 [单容器模板](docker-compose.bt.yml)。模板固定到已验收版本 `ghcr.io/vliso/sub2apipro:0.2.34`，绑定 127.0.0.1:8080。持久化目录 /www/wwwroot/sub2apipro 映射到 /data，包含 app、postgres 和 redis。不要把它作为网站静态目录。升级时先替换为已验收的明确版本或 digest。
- 标准 Compose 使用 [命名卷](docker-compose.yml) 或 [本地目录](docker-compose.local.yml)，应用、数据库和 Redis 分开运行。新安装从 .env.example 生成 .env 并核对 IMAGE_TAG。Docker 部署包的示例指向本次发布版本，源码模板保留兼容版本。升级时只更新原 .env 中的镜像版本，保留密钥和数据目录。
- Linux 二进制使用 [systemd 模板](sub2apipro.service)，需要单独准备 PostgreSQL 和 Redis。

完整步骤见 [部署手册](MANUAL_DEPLOY.md) 和 [反向代理说明](baota/README.md)。升级前保留原镜像摘要，验证停机备份、独立恢复和数据库版本兼容性。切换模板前单独迁移配置、数据库、缓存和密钥，切勿直接覆盖生产目录。
