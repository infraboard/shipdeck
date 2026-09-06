# 演示支付服务

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-payment`
- **建议场景**：`gray+approval`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

高关键模拟支付（内存）。适合灰度 + 审批门禁；可用 `X-Demo-Lane` 观察染色头。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-payment:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
