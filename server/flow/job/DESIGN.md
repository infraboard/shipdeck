# 插件市场（Job）产品设计

> 产品面称「插件市场」，后端资源仍是 `flow/job`。  
> 本文描述货架分类、与 `purpose` 的正交关系，以及列表筛选约定。API 细节见 [README.md](./README.md)。

## 1. 定位

| 对用户 | 对研发 |
|--------|--------|
| 插件市场 | `mflow_jobs` / `GET /job` |
| 上架插件 | Create / Publish Job |
| 流水线模板选插件（后续） | `RefJobName` 引用已发布 Job |

编排画布（DAG）不在本模块本轮范围；本轮只把 Job 货架产品化为可粗可细的分类市场。

## 2. 三套正交维度

```text
category（一级） × subcategory（二级，可选） × purpose（适用场景） × runner_type（执行器）
```

| 维度 | 字段 | 含义 | 市场用法 |
|------|------|------|----------|
| 能力分类 | `category` | 插件「做什么」 | **货架主轴**（Chip） |
| 细分 | `subcategory` | 语言 / 形态等细化 | 选中一级后再筛 |
| 适用场景 | `purpose` | 给谁挂（流水线/定时/轮转…） | 工具栏辅筛 |
| 执行器 | `runner_type` | 怎么跑 | 工具栏辅筛，不当分类 |

**不要**用 `purpose=pipeline` 当市场一级分类——编排插件几乎都是 pipeline，货架会塌成一坨。

## 3. 两级筛选：可粗可细

### 3.1 规则

1. **一级 `category`：平台 catalog 固定**，用户不可自创一级。
2. **二级 `subcategory`：可选**；catalog 按一级挂载预置 + 允许自定义字符串。
3. **粗**：只填 / 只筛一级（如 `deploy`）。
4. **细**：再填 / 再筛二级（如 `deploy` + `container`）。
5. 列表二级 Chip 选项 = **catalog 预置 ∪ 本空间该一级下 distinct 值**（`GET /job/subcategories?category=`）。

### 3.2 一级枚举

| value | 中文 |
|-------|------|
| `source` | 源码 |
| `artifact` | 制品准备 |
| `build` | 构建 |
| `test` | 测试 |
| `security` | 安全 |
| `deploy` | 部署发布 |
| `notify` | 通知 |
| `ops` | 运维与治理 |
| `utility` | 通用工具（历史空值回填默认） |
| `other` | 其他 |

### 3.3 二级预置（示例，权威在 enum-catalog）

| 一级 | 预置二级 |
|------|----------|
| `build` | go / java / node / python / image / other |
| `deploy` | vm / container / k8s / serverless / other |
| `test` | unit / integration / e2e / other |
| `security` | sast / sca / image_scan / other |
| 其余 | 可无二级或仅 other |

自定义二级：任意非空字符串（裁剪空白），**不必**出现在 catalog；筛选时仍可通过 distinct 拉出。

### 3.4 明确不做

- 用户自创一级类目
- 三级树
- 跨空间「全局热门二级」聚合

## 4. Catalog 与 API

| 路径 | 说明 |
|------|------|
| `GET /job/enum-catalog` | `categories[]` 树（含 `children`）+ statuses / purposes … |
| `GET /job/subcategories?category=` | 本空间可见 Job 在该一级下已有二级 distinct |
| `GET /job?category=&subcategory=` | 列表过滤 |

前端禁止再写死一级/二级 OPTIONS；只消费 catalog + distinct。

## 5. 数据与回填

- 新建默认：`category=utility`，`subcategory` 空。
- AutoMigrate 后：空 / NULL `category` → `utility`。
- 校验：`category` 必须是平台枚举；`subcategory` 自由字符串。

## 6. 产品文案约定

| 场景 | 对用户说 | API |
|------|----------|-----|
| 货架 | 插件市场 / 分类 / 细分 | `category` / `subcategory` |
| 谁能用 | 适用场景 | `purpose` |
| 怎么跑 | 执行器 | `runner_type` |
| 模板引用（后续） | 选择插件 | `RefJobName` |

## 7. 市场货架 UI

- **默认卡片视图**：响应式网格，点击卡片进详情；底栏调试 / 编辑 / 更多。
- **可切表格视图**：Hero 右侧卡片 / 列表切换；偏好写入 `localStorage`（`devops.plugin-market.view`）。
- **筛选分层**：一级下划线导航 → 二级浅底细分条 → 搜索 + 辅筛（状态/场景/执行器）+ 结果数。
- 卡片展示：头像（logo/icon 或首字母）、标题、编码、摘要、分类/场景/执行器标签、状态。
- **开发手册**：Hero「开发手册」→ `/develop/jobs/handbook`（退出码、I/O、Callback、失败策略、上架清单）。
