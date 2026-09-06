# 应用配置块（Config Block）前端 UI 规约

> **状态：已落地（含多文件 + Nginx）**  
> **关联**：[DESIGN.md](./DESIGN.md) 领域模型与 API；枚举来自 `GET /deploy_config/catalog`（遵守 backend-catalog 规约）。

---

## 1. 页面地图

| 路由 | 页面 | 说明 |
|------|------|------|
| `/ops/config-blocks` | 公共配置列表 | 按环境筛选；文件块显示「N 个文件」标签 |
| `/ops/config-blocks/create` | 新建公共块 | 独立表单页 |
| `/ops/config-blocks/:id` | 公共块详情 | 基本信息 + 版本历史 Tab |
| `/ops/config-blocks/:id/edit` | 编辑公共块 | 保存即升版 |
| `/ops/deploy-units/:id/config` | 单元应用配置 | 关联 / 发布 / 历史 |
| `/ops/deploy-units/:id/config-blocks/create` | 新建私有块 | `owner=当前单元` |
| `/ops/deploy-units/:id/config-copy` | 跨环境复制向导 | 四步向导 |

---

## 2. 文件块：单文件 vs 多文件

| 场景 | 判定 | UI 行为 |
|------|------|---------|
| 单文件（legacy） | `file_entries` 空或仅 1 条 | `file_content` / `default_mount_path` 与 `file_entries[0]` 同步 |
| 多文件 | `len(file_entries) > 1` | 各条目自带 `mount_path`；关联层不覆盖路径 |

**编辑组件**：`ConfigFileEntriesEditor`

- 折叠面板展示每个文件（路径 + 权限 + CodeMirror）
- 底部：**添加文件**、**导入本地文件**（多选）
- 挂载路径：`MountPathPresetInput`（手动输入 + **常用**下拉 + **浏览**目录树）
- 删除：仅在展开面板内，带二次确认；单文件时不可删
- 格式 `nginx`：语法高亮 + 前后端基础校验（花括号 / 分号 / 引号）

**展示组件**：

- 详情 / 版本弹窗：多文件用折叠列表；单文件沿用原布局
- 版本 diff：`files_added` / `files_removed` / `files_modified`（按 `mount_path`）

---

## 3. 部署单元 · 应用配置 Tab

### 3.1 已关联表格

| 列 | 单文件块 | 多文件块 |
|----|----------|----------|
| 挂载路径 | 可编辑；可「同步块默认路径」 | 显示「N 个文件」+ tooltip 列出全部路径 |
| 路径落后提示 | 对比 `default_mount_path` | **隐藏** |
| merge 模式 | 支持 merge/overwrite | **禁用**（`mount_merge_mode` 清空） |

### 3.2 关联公共配置弹窗

- 下拉项：文件块展示路径摘要（单路径 / `N 个文件`）
- 校验：单文件需有默认路径；多文件需每条 `mount_path` 已填
- 创建关联时不传 `mount_path`（由块内路径或块默认路径决定）

### 3.3 发布预览 / 复制向导

- 关联快照含 `file_entry_count`、`file_entry_paths`
- 挂载列：`formatConfigAttachmentMountLabel()` 统一展示
- 生效配置区：按路径排序展示脱敏文件内容

---

## 4. 共享工具（`web/src/utils/deployConfig.js`）

| 函数 | 用途 |
|------|------|
| `resolveConfigBlockFileEntries(block)` | 解析文件条目（含 legacy 回退） |
| `isMultiFileConfigBlock(block)` | 是否多文件块 |
| `isAttachmentMountPathStale(...)` | 单文件挂载是否落后（多文件跳过） |
| `formatConfigAttachmentMountLabel(item)` | 快照/列表挂载列文案 |
| `configAttachmentMountTooltip(item)` | 挂载列 tooltip |

挂载路径预设与目录树：`mountPathPresets.js`（UX 常量，非 catalog）

---

## 5. 交互规约摘要

1. **复杂表单用独立页**（`ConfigBlockFormPage`），不用 Modal 承载整块编辑。
2. **disabled 须告知原因**（关联、发布、挂载同步等）。
3. **详情页 Hero + 卡片**；版本 Tab 锚定 URL `?tab=versions`。
4. **枚举/状态文案**一律从 catalog API 加载，前端不维护 OPTIONS 常量副本（展示用 reactive 数组除外）。

---

## 6. 非目标（当前版本）

- 真实容器文件系统浏览（仅提供常见路径目录树）
- `nginx -t` 级深度校验
- 配置块级完整 ACL（沿用 visibility + ConfigPolicy + Secret 权限）
