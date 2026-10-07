# 本地网关改造：从 NodePort 到集群内寻址

> 目标：本地不再给**每个业务**开 NodePort，让网关与业务同网寻址（ClusterIP / Service DNS）——
> 也就是真实生产的形态。本文只描述方案与步骤，**不改变当前环境**。

## 1. 为什么现在非要 NodePort

```
[宿主机] 平台 :8080 / 浏览器
   │
[Docker] APISIX 容器  ──✗──>  [k8s] 业务 Pod (ClusterIP 10.x)
                                 ↑ ClusterIP 从集群外不可达
```

网关在集群外，业务在集群内 → 必须给每个业务开一个洞。两条路：

| 办法 | 现成脚本 | 代价 |
|---|---|---|
| NodePort | `make apisix-prod-up` 那套 + `demo-backend-nodeport.sh` | 占用主机端口、易冲突；生产不这么做 |
| `kubectl port-forward` | `demo-backend-pf.sh` | 每个服务一个进程，pod 缩容/重建即断（脚本 5s 看护兜住） |

生产里网关和业务同网，两种都不需要。

## 2. 好消息：平台已经内置「集群内模式」，不用改代码

`server/mdeploy/deploy_unit/backend_ref.go`：

```go
// BackendRefFromService 与正式槽同一套可达写法：集群外网关跟 serving 的 host + NodePort；集群内用 ClusterIP。
func BackendRefFromService(ep ServiceEndpoint, servingBackend string) string {
    if backendHostLooksOffCluster(servingBackend) {
        return net.JoinHostPort(host, strconv.Itoa(ep.NodePort))   // 集群外
    }
    if ip := strings.TrimSpace(ep.ClusterIP); ip != "" && !strings.EqualFold(ip, "None") {
        return net.JoinHostPort(ip, strconv.Itoa(port))            // 集群内
    }
    return net.JoinHostPort(name+"."+ns+".svc", strconv.Itoa(port)) // 兜底用 Service DNS
}
```

`server/mdeploy/deploy_unit/pre_release_path.go`：

```go
func backendHostLooksOffCluster(ref string) bool {
    switch host {   // 只认这几个
    case "127.0.0.1", "localhost", "host.docker.internal", "::1", "0.0.0.0":
        return true
    }
    return false
}
```

**触发器就是「正式槽（serving）的 `backend_ref` 长什么样」**：

| serving 的 backend_ref / exposure | 平台行为 |
|---|---|
| `host.docker.internal:30100`（现状） | 判为集群外 → 给 pre/gray 槽建 **NodePort**，backend_ref 写 `host:NodePort` |
| `demo-shop-web-prod.default.svc:80` | 判为集群内 → 槽用 **ClusterIP**，backend_ref 写 ClusterIP / `svc.ns.svc:port` |

另外 `preReleaseExposureType()`：serving 的 `exposure.type` 若是 `node_port` / `load_balancer` 会**直接沿用**。
所以切换时 serving 单元的 exposure 要设成 `cluster_ip`，否则仍会走 NodePort。

## 3. 目标形态

```
[宿主机] 平台/浏览器
   │  port-forward（网关自身两个口，即"前门"）
   ▼
[k8s apisix-prod] APISIX ──ClusterIP / svc.ns.svc──> 业务 Pod
[k8s apisix-e2e ] APISIX ──ClusterIP / svc.ns.svc──> 业务 Pod
```

- 业务 Service 全部回到 **ClusterIP**，NodePort 全部撤掉
- 宿主机只留网关自身的 Admin / 数据面转发（生产里对应 LB / Ingress，不是"给每个业务开洞"）
- 两个网关实例（prod / e2e）各自一个 namespace，因为 `config.yaml` 里 `etcd.host` 写死 `http://etcd:2379`，同 namespace 内可直接解析 —— **配置文件不用改**

## 4. 落地物

| 文件 | 作用 |
|---|---|
| `server/pkg/apisix/testdata/k8s/apisix.yaml` | 集群内 etcd + APISIX（Deployment / Service / PVC） |
| `server/scripts/apisix-k8s-up.sh` | `up` / `pf` / `down`；ConfigMap 从仓库文件生成，避免清单与源码不同步 |
| 本文 | 迁移步骤与回滚 |

脚本自带宿主机 port-forward 看护（5s 巡检，断了自动拉起）。

## 5. 迁移步骤

### 阶段 0：并行起一套，不动现有环境

```bash
./server/scripts/apisix-k8s-up.sh up prod --admin-port 29180 --data-port 29080
./server/scripts/apisix-k8s-up.sh up e2e  --admin-port 29181 --data-port 29081
```
换一组端口就能和现有 Docker 网关并存，互不影响。

验证「网关 pod 能直达 ClusterIP」：

```bash
kubectl exec -n apisix-prod deploy/apisix -- \
  curl -s http://demo-shop-web-prod-gray.default.svc:80/version
```

### 阶段 1：切换

```bash
# 1) 停掉 Docker 那两套（保留 etcd 数据没有意义，切完就不用了）
make apisix-prod-down
make apisix-down

# 2) 用默认端口起集群内网关（端口与原来一致 → 平台设施配置不用改）
./server/scripts/apisix-k8s-up.sh up prod
./server/scripts/apisix-k8s-up.sh up e2e

# 3) 把 serving 单元改成集群内写法（见第 6 节对照表）
#    exposure.type -> cluster_ip；backend_ref -> <svc>.<ns>.svc:<port>
#    只改 serving，pre/gray 槽的 backend_ref 让平台在下次同步时按 ClusterIP 重写

# 4) 触发一次 pre/gray 槽同步，让平台按新模式写 backend_ref、并把 Service 建/改成 ClusterIP
```

### 阶段 2：收尾

- `kubectl get svc -n default` 确认不再有 NodePort
- `make check-env` 第 5 节的「上游节点存活」需要改成**在集群内探测**（见第 9 节）

## 6. backend_ref 改写对照表

| 单元 | 现在 | 改为 |
|---|---|---|
| `demo-shop-web-prod`（serving，未部署） | `host.docker.internal:30100` | `demo-shop-web-prod.default.svc:80` |
| `demo-shop-web-prod-gray` | `host.docker.internal:30106` | `demo-shop-web-prod-gray.default.svc:80` |
| `demo-shop-web-prod-pre` | `host.docker.internal:30699` | `demo-shop-web-prod-pre.default.svc:80` |
| `demo-worker-prod-pre` | `host.docker.internal:30668` | `demo-worker-prod-pre.default.svc:80` |
| `demo-shop-api-prod-slot-a/b` | `host.docker.internal:30101/30102` | `demo-shop-api-slot-a/b.default.svc:8080` |
| `demo-order-prod-blue/green` | `host.docker.internal:30103/30104` | `demo-order-blue/green.default.svc:8080` |
| `demo-payment-prod-slot-a/b` | `host.docker.internal:30105/30107` | `demo-payment-slot-a/b.default.svc:8080` |
| `demo-inventory-prod-slot-a/b` | `host.docker.internal:30108/30110` | `demo-inventory-slot-a/b.default.svc:8080` |
| `demo-gateway-prod-slot-a/b` | `host.docker.internal:30109/30111` | `demo-gateway-slot-a/b.default.svc:8080` |
| test 环境各槽 | `host.docker.internal:3008x/3009x` | 同名 `demo-*.default.svc:8080` |
| `devops-server-pre-release` | `10.98.200.111:80`（本来就是集群内） | `devops-server-pre-release.default.svc:80` |

> 注意 port：`demo-*-prod-pre` / `demo-shop-web-prod-gray` 的 Service 端口是 **80**，
> `slot-a/b`、`demo-order-blue/green`、`demo-shop-web-test` 是 **8080**。写错端口会 502。

## 7. 验证清单

```bash
# 网关 → ClusterIP
kubectl exec -n apisix-prod deploy/apisix -- curl -s http://demo-shop-web-prod-gray.default.svc:80/version

# 宿主机 → 网关 → 灰度槽（Host 方案不受影响）
curl -s -H 'Host: demo-shop-web-prod.local' -H 'X-Gray-Uid: user-id-01' \
  http://127.0.0.1:19080/version        # 期望 slot=gray

# 不带头 -> 正式槽（正式槽发布后才有 200；未发布时 502 是如实的）
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: demo-shop-web-prod.local' \
  http://127.0.0.1:19080/version

# 平台上点一次「灰度测试」，ok=true
make check-env
```

## 8. 回滚

```bash
./server/scripts/apisix-k8s-up.sh down prod
./server/scripts/apisix-k8s-up.sh down e2e
make apisix-prod-up && make apisix-up     # 起回 Docker 那两套
# 再把 serving 单元的 exposure.type 设回 node_port、backend_ref 设回 host.docker.internal:30xxx
```

## 9. 注意与副作用

1. **`make check-env` 的上游存活探测要挪进集群**：宿主机不解析 `svc.default.svc`，
   第 5 节目前把「私网 IP」判为 WARN 所以不会误报 FAIL，但**真探测**要改成在 APISIX pod 里跑
   （`kubectl exec ... -- nc -z <svc> <port>`），否则这一项会退化成"只检查 DNS 形态"。
2. **etcd 必须带持久卷**：清单里用的是 PVC。若图省事用 `emptyDir`，pod 一重建路由表全丢。
3. **插件走 ConfigMap + subPath**：subPath 挂载**不会**随 ConfigMap 更新而同步，改 `shipdeck-admit.lua`
   之后要 `kubectl rollout restart deploy/apisix -n apisix-prod`。
4. **镜像本地已有**（Docker Desktop 的 k8s 与 Docker 共用镜像库），所以清单用
   `imagePullPolicy: IfNotPresent`，不会被系统代理卡住 pull。换机器时记得先
   `docker pull` / `docker-pull-daocloud.sh`。
5. **端口不变则平台设施不用改**：`local-apisix-prod` 的 `address=http://127.0.0.1:19180`、
   `dataplane_url=http://127.0.0.1:19080` 保持成立。
6. **Host 方案不受影响**：入口路由的 `hosts` 与白名单链路照旧，切完只需确认
   `Host: demo-shop-web-prod.local` 仍能命中入口路由。

## 10. 与「系统组件自安装」的关系

本文描述的是**手工迁移**路径（先让这台机器可用）。
把它变成"点一下安装系统组件"的长期形态，见 [SYSTEM_COMPONENT_INSTALL.md](./SYSTEM_COMPONENT_INSTALL.md)，
其中已确认：

- **D1**：平台自身以**集群外**为第一目标（还要管多套网关与虚拟机部署，且不依赖 k8s 也能用），
  也支持把平台装进集群 —— 因此网关安装后的 Admin/数据面地址必须由**安装过程按 §3 的表推导**，
  本机偏好 **受管 port-forward > 网关自身 NodePort**。
- **D2**：设施（facility）**自动创建 + 允许人工接管**。

也就是说：本文 §5「切换」里的第 2、3 步（起集群内网关、改 exposure/backend_ref）将来会由
组件安装流程自动完成，端口与寻址规则与本文保持一致。
