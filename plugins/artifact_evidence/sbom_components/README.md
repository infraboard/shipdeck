# sbom_components — SBOM 组件解析 Job 插件

这是第一个真实解析器迁出的 Job 插件样板：读取 SBOM 报告正文（平台 `sbom-data` HTML、CycloneDX、SPDX），
把归一化组件作为 `PluginEvidence.metrics.components` 回传。核心不再要求读报告解析 SBOM。

## 先注册 manifest

```json
{
  "plugin_name": "shipdeck-sbom-components",
  "schema": "devsecops/sbom_components@v1",
  "plugin_version": "0.1.0",
  "metrics": ["component_count", "components"],
  "metric_types": {"component_count": "number"}
}
```

用 `POST /api/devops-server/v1/artifact/plugin-manifests` 注册（需要平台系统配置权限）。`components` 是结构化数组，
未声明 `metric_types`，当前只做键白名单；完整的 schema 校验后续补。

## 运行

设置公共 `server_url / api_token / artifact_id` 及 `report_path`（SBOM 报告本地路径；也可由前面扫描 step 生成），Job 会：

1. 解析组件；
2. 以 `kind=plugin` 上报 `plugin_name=shipdeck-sbom-components`、`schema=devsecops/sbom_components@v1`；
3. 核心自动按 schema 重建该制品的 SBOM 组件索引，之后可在 `GET /artifact/sbom-components` 反查。

这不代替扫描或 SBOM 生成；只是把报告解析从核心迁到 Job 插件。旧 `IndexArtifactSBOM` 的报告解析路径保留为兼容 fallback。
