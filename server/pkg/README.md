# server/pkg

跨模块**工具包**，不含业务领域模型。`mdeploy` / `cmdb` / `flow` 都可以引用这里；禁止反过来依赖业务包。

| 包 | 职责 | 谁在用 |
|----|------|--------|
| `catalog` | 字典选项契约（`Option`） | 各模块 `GET /{module}/catalog` |
| `kube` | Kubernetes client-go 封装、清单 dry-run、探活 | mdeploy 部署/实例、cmdb 设施探测 |
| `vm` | VM 部署清单静态校验 | mdeploy 部署配置 |
| `aws` | AWS 部署清单静态校验 | mdeploy 部署配置 |
| `apisix` | APISIX Admin API v3 REST 客户端 | traffic Adapter、网关管理 |
| `promapi` | Prometheus `/api/v1/query` + APISIX `/apisix/prometheus/metrics` 文本解析 | 网关 metrics |

## 边界

```text
server/mdeploy、server/cmdb、server/flow     领域：资源、会话、策略
        │ 调用
server/pkg/*                                 工具：HTTP/K8s/校验/字典
```

不要把 DeployUnit、ReleaseSession、TrafficOp 放进 pkg。平台差异校验可以进 pkg；「这条泳道该切到 green」属于 mdeploy。
