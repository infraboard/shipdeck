# plugin_sample — 通用 PluginEvidence Job 样板

这是按 [Job 插件契约](../../../docs/design/devsecops/06-plugin-job-contract.md) 的**最小可运行样板**，不绑任何扫描器。
真实扫描器照这个形状接入：core 不新增 evidence kind / Go type，只登记 manifest 并通过 `POST /artifact/evidence/plugin` 上报。

## 使用顺序

1. 以平台系统配置权限注册 manifest：`POST /api/devops-server/v1/artifact/plugin-manifests`
   ```json
   {
     "plugin_name": "plugin_sample",
     "schema": "devsecops/plugin_sample@v1",
     "metrics": ["items"]
   }
   ```
2. Job 环境设置 `server_url`、`api_token`、`artifact_id`、`plugin_name`、`plugin_schema`；`plugin_metrics` 是 JSON 对象。
3. 运行镜像，Job 调 `POST /artifact/evidence/plugin`；核心校验 manifest 和 metrics 白名单后写 PluginEvidence。
4. 在 QualityRule 中用 `kind=plugin`、`plugin_name`、`metric_thresholds` 判断门禁。插件不返回最终放行。

示例：

```bash
plugin_metrics='{"items":2}' plugin_name='plugin_sample' \
plugin_schema='devsecops/plugin_sample@v1' plugin_version='0.1.0' \
dry_run=true ./plugin_sample
```

## 边界

- 这仅是契约样板，不是扫描器；不要把它当真实安全检测。
- 真实插件自己的 manifest 必须在 Artifact 核心注册；未注册或 disabled 会被拒绝。
- `plugin_metrics` 里的每个键必须在 manifest 的 `metrics` 白名单内。
