# 宝塔反向代理

全程使用宝塔界面时，先按 [宝塔面板可视化部署教程](../BAOTA_VISUAL_TUTORIAL.md) 完成镜像、容器、反代、HTTPS、验收、更新和回滚。本文保留反向代理参数说明，便于在站点配置页面核对。

宝塔 Docker 编排和备份步骤见 [部署手册](../MANUAL_DEPLOY.md)。默认单容器上游为 127.0.0.1:8080。

1. 核对宝塔已有 Nginx 配置。仅在 http 块合并 http.conf 所需配置，站点配置参考 site.conf。按实际域名、证书、端口修改，避免重复定义。
2. 检查代理透传 Host、客户端地址和协议，保留流式响应、WebSocket 升级及业务所需的请求大小和超时。执行 nginx -t 成功后再重载。
3. 分别检查本机和公网 /health，再验证 HTTPS、用户登录、控制台和流式首字响应。容量测试仅在隔离环境进行。

config.example.yaml 是独立二进制部署的参考配置。系统服务模板使用 /opt/sub2apipro/sub2apipro 和 /opt/sub2apipro/data。单容器配置在 /data/app，勿直接套用二进制的目录和数据库配置。
