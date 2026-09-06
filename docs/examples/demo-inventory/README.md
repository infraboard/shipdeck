# 演示库存服务

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-inventory`
- **建议场景**：`gray/header`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

内存库存与预留。灰度 / Header 染色时对比 `/stock/{sku}` 与预留结果中的 version。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-inventory:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
