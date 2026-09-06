# service_instance

多态运行成员：Pod / Container / VM …

- `SyncServiceInstances`：
  - **K8s**：按 DeployUnit.`Target.facility_ref` / `facility_pool`（兼容 `cluster_*`）经 `facility.ResolveFacilityAccess` 解析凭证，REST 列 Pod 并 Upsert；失败回退占位副本
  - 其它平台：按期望副本生成 `replica-N` 占位
- 详见上级 [READMD.md](../READMD.md)
