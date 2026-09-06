# 演示商城 API

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-shop-api`
- **建议场景**：`canary`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

内存商品列表。金丝雀发布时用 `/api/info` 或 `/version` 观察版本分布。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-shop-api:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
