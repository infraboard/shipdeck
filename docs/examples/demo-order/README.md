# 演示订单服务

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-order`
- **建议场景**：`blue_green`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

内存订单。蓝绿切换前后用 `POST/GET /orders` 验证流量落在哪一套。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-order:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
