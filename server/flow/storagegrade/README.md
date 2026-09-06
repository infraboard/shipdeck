# storagegrade

通用存储等级与异步清理框架。

| 等级 | 值 | 默认保留 |
|------|----|----------|
| Low | 0 | 7 天 |
| Medium | 1 | 30 天 |
| High | 2 | 180 天 |
| Permanent | 3 | 永不按时间清理 |

业务通过 `RegisterCleanable` 接入；Worker 持锁 `storage:purge` 分批删除。  
保留策略由 `mcenter/sysconfig` 的 `storage.retention` 配置，前端「系统设置 → 数据保留」管理。
