# 部署规格（deploy_spec）

> 状态：**已落地（MVP）**  
> 包路径：`server/mdeploy/deploy_spec`  
> 上级域：[mdeploy READMD.md](../READMD.md)

## 一句话

**预置是推荐起点；导入前的比例缩放与自由改字段是前端辅助工具**，帮用户快速定制「跑多大」；导入后成为环境规格。创建单元必有规格类型（`spec_profile`）；未指定规格 Id 时，**Resolve 回落到该类型下的默认档**。与 [deploy_template](../deploy_template/README.md)（骨架）正交。

## 核心流

```text
选部署方式 → 四类(通用/CPU/内存/IO)×尺码 统一微调 → 一次性导入 → 环境规格
                                                              ↓
                              Resolve: 显式 id → 该类型默认 → 该类型 medium → none
```

## 分组键 deploy_mode

对齐创建页四卡：`k8s` | `vm` | `lambda` | `aws_stack`（不是裸 platform）。

## 预置档

- **类型 profile**：`general` / `cpu` / `memory` / `io`
- **尺码 size**（T-shirt）：`tiny` 超小 / `small` 小 / `medium` 中 / `large` 大 / `xlarge` 超大
- **相对成本**：`cost_index`（中档≈4×为基准，超小1 … 超大16），用于选型控本，非账单金额

唯一性（启用中）：非 custom 为 `(env, deploy_mode, profile, size)`。

推荐默认：各类型通常为该类型的 `medium`。

## 默认规格

每个 `(environment_id, deploy_mode, profile)` 至多一条 `is_default=true`（按类型设默认）。  
Resolve：`deploy_spec_id` → 该类型默认 → 该类型 medium（提示）→ `none`。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/deploy_spec/catalog` | modes / profiles / sizes / presets |
| GET | `/deploy_spec/presets/{mode}/{profile}/{size}` | 单条预置 |
| POST | `/deploy_spec/import` | 导入最终 spec |
| POST | `/deploy_spec/resolve` | 显式或默认 |
| POST | `/deploy_spec/preview-scale` | CPU/内存比例预览 |
| GET/POST/PUT/DELETE | `/deploy_spec` | CRUD；PUT 可设默认 |

表：`mdeploy_deploy_specs`。
