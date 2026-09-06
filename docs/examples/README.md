# 发布全流程演示样例

一组**无数据库**的轻量 HTTP / Worker 服务，对应阿里云镜像仓库：

`registry.cn-hangzhou.aliyuncs.com/godev/<name>`

用于在本平台走通：**应用创建 → 构建/登记制品 → 部署单元 → 发布会话 / 发版单 / 全链路** 全场景。

## 清单

| 目录 / 镜像 | 默认端口 | 建议发布场景 | 说明 |
|-------------|----------|--------------|------|
| `demo-shop-web` | 8080 | 直发 / 滚动 | 静态店面页，展示版本号 |
| `demo-shop-api` | 8080 | 金丝雀 | 商品 API，内存数据 |
| `demo-order` | 8080 | 蓝绿分批 | 下单 / 查单，内存 |
| `demo-payment` | 8080 | 灰度 + 审批 | 高关键模拟支付 |
| `demo-inventory` | 8080 | 灰度 / Header 染色 | 库存预留 |
| `demo-gateway` | 8080 | 全链路入口 | 聚合下游健康与路由表 |
| `demo-worker` | 8080 | 直发 / 逐台（无流量） | 后台任务，内存队列 |

公共约定：

- `GET /healthz`、`GET /ready`、`GET /version`
- 环境变量：`PORT`（默认 8080）、`VERSION`（默认 `v1.0.0`）、`SERVICE_NAME`
- **不依赖** MySQL / Redis / 外部中间件；进程内内存即可演示切流与版本差异

## 快速构建推送

```bash
# 需已 docker login registry.cn-hangzhou.aliyuncs.com
cd docs/examples
make build-all TAG=v1.0.0
make push-all  TAG=v1.0.0
# 再打一版便于金丝雀/蓝绿对比
make build-all TAG=v1.1.0
make push-all  TAG=v1.1.0
```

单服务：

```bash
make build NAME=demo-order TAG=v1.0.0
make push  NAME=demo-order TAG=v1.0.0
```

本地跑：

```bash
cd demo-shop-api && go run . 
# curl localhost:8080/version
```

## 平台侧建议配置

1. **应用**：每个目录对应一个应用（单仓单服）；`repo` 可先指向本 monorepo 子路径，或拆成独立 Git 仓。
2. **服务字段**：语言 `go`，Dockerfile `Dockerfile`，端口 `8080`，健康检查 `/healthz`。
3. **制品镜像**：`registry.cn-hangzhou.aliyuncs.com/godev/<name>:<tag>`。
4. **导入应用元数据**：可用 `apps-import.json` 在「应用管理 → 导入」预填标识与描述（仍需补仓库地址等后创建；或按表手建）。

### 场景编排建议

```text
直发滚动     demo-shop-web
金丝雀       demo-shop-api
蓝绿         demo-order
灰度+审批    demo-payment
灰度染色     demo-inventory
全链路 Program  gateway → api → order → payment → inventory
无流量 Worker   demo-worker
```

## 目录结构

每个样例均为独立可构建单元：

```text
demo-xxx/
  main.go
  go.mod
  Dockerfile
  README.md
```
