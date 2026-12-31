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
