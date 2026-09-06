# 演示异步 Worker

- **镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/demo-worker`
- **建议场景**：`direct/sequential`
- **端口**：`8080`（`PORT`）
- **健康检查**：`/healthz`

无流量工作负载。内存任务队列 + 后台消费，适合直发/逐台发布验证。

## 本地

```bash
go run .
# 或
docker build -t registry.cn-hangzhou.aliyuncs.com/godev/demo-worker:v1.0.0 --build-arg VERSION=v1.0.0 .
```

公共接口：`/healthz` `/ready` `/version`
