# 发版卡性能加固 Review

## 设计依据

- `docs/design/apprelease-performance/README.md`：现有详情水合与前端模板的性能复核、批量设计、非目标与回滚原则。

## 落地与偏差

- 后端没有新增重复 endpoint：扩展 `QueryServiceDeployRequest.DeployUnitIds`，在详情读请求内预热环境部署单元、批量 live 制品；小单（<4 成员）不触发预热，失败回退原查询。
- 前端用 `stageMemberLookups` 把成员/绑定/执行查找从 O(n²) 降到 O(n)；`selectedStageRows` 与 `stageProgressByKey` 缓存；表格渐进渲染 20 行/次；名称映射 60 秒缓存。
- 未做虚拟滚动；未把全站浏览器回归、生产容量压测纳入本轮。无业务语义变更。

## 验证命令 / 结果

- `go test ./server/mdeploy/apprelease/impl ./server/mdeploy/service_deploy/impl`：PASS
- 本地 MySQL/API 对照（中位数，同一 fixture 3 次）：30 服务 draft `Questions` 155→51，延迟 103.9→41.2ms；7 服务 in-progress 701→539，667.4→504.0ms。
- headless Chrome 30 服务页面：初始 20 行 + 展开按钮；点击后 30 行，无 runtime error。
- `go test ./...`：PASS；`go vet ./...`：PASS；web `type-check`：PASS；web `build-only`：PASS。

## 风险与后续

- `Questions` 为开发机指标，含少量噪声；不作为生产 SLA。
- 剩余明显热点：会话结算、补救单更多历史/pipeline 状态、gateway admit 查询、时间线等；后续可按同一原则逐项批量。
- 临时 30 服务 fixture：发版单已关闭（aborted），23 个临时服务已通过 API 删除；本地 DB 保留这张已关闭的 perf-review 发版单。

---

# Review 2：会话水合与 gateway admit 请求级缓存

日期：2026-12-31

## 复核发现（在 c9521c1 之上）

- 7 服务 in-progress 详情仍有 21 个会话，每个会话独立走 `DescribeReleaseSession` 的详细水合。
  同一份网关 admit 快照（gateway 级共享）被会话逐个读取；关闭前，d00 completed 详情中
  `gateway_admit_*` 查询 39 条（同 gateway 同 namespace 重复 14+14+14、6+6+6）。
- `resolveBaselineServiceDeployID` 在会话缺基线 ID 时直查 ApplicationRelease；同一发版单被 21 个会话反复读，
  同类 `SELECT ... application_releases WHERE id = ? AND namespace = ?` 在 d00 中出现 29 条。
- 这两类都是「同一读请求内输入相同、输出相同」的读，不需要新接口/新表；应复用 `reqcache`。

## 落地

- `GatewayServiceImpl.DescribeAdmit` 用 `reqcache.Memo` 按 `(gateway_id, namespace)` 缓存只读 `AdmitView`；
  未加请求级缓存（写路径）时语义不变，cached view 的调用方均为只读（复核了 admit/session/program 调用点）。
- `resolveBaselineServiceDeployID` 的发版单读取改为 `sessionReleaseForBaselineCached`（按 `(release_id, namespace)`）；
  同请求内多个会话共享一次。
- 新增两组缓存键单测：网关 id/namespace、发版单 id/namespace 必须进键且 trim 规则一致。

## 验证结果

同前文方法：预热后 3 次中位数，本地 MySQL/API，说明为相对值。

| Fixture | 上轮 Questions | 本轮 Questions | 上轮 ms | 本轮 ms |
|---|---:|---:|---:|---:|
| d00c5571 completed (7 服务) | 419 | 355 | 368.1 | 282.2 |
| 3df3a37a in_progress (7 服务) | 539 | 478 | 504.0 | 439.2 |
| ebb15708 draft (7 服务) | 104 | 104 | 81.5 | 88.4（噪声） |

- d00 的 `gateway_admit_*` Execute 从 39 条降到 6 条；`SELECT ... application_releases WHERE id ...` 从 29 条降到 4 条。
- `go test ./...`、`go vet ./...`：PASS。
- 本轮只改后端读缓存；不改前端、不改业务写路径。
