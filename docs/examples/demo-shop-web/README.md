# 演示商城前端

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-shop-web`
- **建议场景**：`direct/rolling`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

简易 HTML 店面，页头展示 VERSION，便于直发/滚动对比新旧版本。无数据库。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-shop-web:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
