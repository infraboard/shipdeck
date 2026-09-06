# 演示业务网关

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-gateway`
- **建议场景**：`full_link_entry`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

全链路入口。通过环境变量配置下游，提供路由表与聚合健康检查（不依赖真实 DB）。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-gateway:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
