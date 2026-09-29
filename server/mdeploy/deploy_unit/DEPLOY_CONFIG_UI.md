# 部署配置 UI 设计（运行面概览 + 部署配置 Tab）

> **状态：P0–P3 已落地（2026-08）**  
> **范围**：部署单元详情页 — **运行面概览**（≤3 行）+ **部署配置** Tab（按平台分组件、双模式编辑）  
> **关联**：[DESIGN.md](../DESIGN.md) §1.8 产品命名、§3.9 页面结构；数据模型 `WorkloadSpec` / `ExposureSpec`（`model.go`）

---

## 1. 设计目标

| 目标 | 说明 |
|------|------|
| **信息分层** | 跨平台共性 → 运行面概览；平台差异 → 部署配置 Tab 内独立组件 |
| **双受众** | 运维 / 有 K8s 经验 → **YAML 原生**；普通开发 → **可视化**（服务器/机器/端口等通用概念） |
| **可校验** | 保存前必须通过 **语法校验 + 集群 dry-run**（K8s `Server-Side Apply` dry-run 或等价 API） |
| **不混装** | K8s / VM / Lambda 各自一套 View + Edit，禁止一个大表单 `v-if` 堆叠 |
| **产品化** | 紧凑概览、明确状态、编辑有模式切换与保存闸门，符合 DevOps 浅色 Hero + 卡片规约 |

---

## 2. 信息架构（三层）

```text
┌─────────────────────────────────────────────────────────────┐
│ Hero：名称 · phase · 快捷操作（重启/停止/释放/删除/快速部署）   │
├─────────────────────────────────────────────────────────────┤
│ 运行面概览（全 Tab 常驻）                                      │
│  L1 健康 + phase Tag                                          │
│  L2 环境 · 平台/形态 · 运行包（一行摘要）                      │
│  L3 状态一句（左侧色条强调）                                   │
│  基本信息格（默认可见）：运行域/目标引用/发布策略/制品/运行包…    │
│  右侧：就绪环形图 ready/desired + 刷新                         │
│  「查看问题与事件」→ 弹窗（仅 issues / conditions）            │
├─────────────────────────────────────────────────────────────┤
│ Tab：部署配置 | 应用配置 | 运行实例 | 部署记录 | 操作记录       │
│       ↑ 本设计主体                                            │
└─────────────────────────────────────────────────────────────┘
```

**原则**：

- **观测态**（健康、就绪、运行域、制品、摘要、诊断）→ 运行面概览（基本信息不再藏在弹窗里）
- **期望态**（副本、镜像、资源、访问）→ 部署配置 Tab（`WorkloadConfigViewShell` 指标卡 + 投放细节）
- **身份/档案**（环境、投放目标、发布档案）→ 编辑页 `WorkloadTargetSummaryCard`；详情 Tab 内不再折叠档案条

---

## 3. 运行面概览

### 3.1 行内容（定稿）

| 区域 | 内容 | 数据源 |
|------|------|--------|
| **L1** | `运行面概览` + 健康 Tag + phase Tag | `runtime.health`, `basic.phase` |
| **L2** | `{env}` · `{platform}/{kind}` · 运行包 `{package_ref}`（超长省略） | `basic`, `runtime.package_ref` |
| **L3** | 状态一句（色条背景 + `runtime.summary` 或首条 issue 摘要） | `runtime.summary`, `issues[]` |
| **基本信息格** | 运行域、目标引用、发布策略、制品、运行包、运行摘要 | `basic`, `runtime` |
| **就绪环** | `ready/desired` 环形进度（绿/橙/红随健康态） | `runtime.ready_count/desired_count` |

### 3.2 问题与事件弹窗

- **仅**展示：issues 列表、conditions 表、phase 平台说明
- **不再**重复基本信息格（已上提到概览卡片）

### 3.3 空态 / 加载

- 未部署：`健康=未创建` + L3「尚未部署到运行环境」
- 加载：骨架仅 L1–L2，不撑高页面

---

## 4. Tab：「基础信息」→「部署配置」

| 项 | 变更 |
|----|------|
| Tab `key` | `basic` → **`workload`**（避免与 `config` 应用配置混淆） |
| URL | `?tab=workload`（旧 `basic` 兼容重定向一版） |
| 标题 | **部署配置** |
| 内容 | 平台专属 **DeployWorkloadConfigPanel**（展示默认；编辑进独立页或 Drawer） |

**与应用配置的分工**

| Tab | 管什么 | 典型对象 |
|-----|--------|----------|
| **部署配置** | 跑几个、用什么包、占多少资源、怎么对外访问 | Deployment、Service、VM 规格… |
| **应用配置** | 业务 env、配置文件、密钥引用 | ConfigBlock；Tab 顶栏用 `DeployUnitAppConfigOverview`（与部署配置指标格同风格） |

---

## 5. 组件体系

### 5.1 目录（前端）

```text
web/src/components/deploy-workload-config/
├── index.js                          # resolvePanel(platform, kind)
├── DeployWorkloadConfigPanel.vue     # 路由壳：只读/编辑切换、模式切换
├── shared/
│   ├── ConfigModeSwitch.vue          # 可视化 | YAML/JSON（Segmented）
│   ├── ConfigSaveBar.vue             # 校验 → 保存闸门（sticky）
│   ├── ConfigValidateResult.vue      # dry-run 结果 / 校验通过提示
│   ├── WorkloadConfigViewShell.vue   # 只读：标题 + 指标格 + 投放细节 + 编辑 CTA
│   ├── WorkloadConfigMetric.vue      # 指标卡（可选 icon slot）
│   ├── WorkloadConfigEditShell.vue   # 编辑：工具栏 + 表单卡片 + 校验区样式
│   ├── WorkloadTargetSummaryCard.vue # 编辑页投放与档案（常开展示）
│   ├── WorkloadReadinessRing.vue     # 运行面概览就绪环
│   └── WorkloadOverviewFact.vue      # 运行面概览基本信息格（带 icon）

web/src/components/
├── DeployUnitAppConfigOverview.vue   # 应用配置 Tab 顶栏
├── DeployUnitInstancesTabOverview.vue
├── DeployUnitDeploysTabOverview.vue
└── shared/
    ├── DetailTabOverviewShell.vue    # Tab 顶栏：标题 + 说明 + 指标格
    ├── DetailTabMetricChip.vue
    └── DetailTabStatusPanel.vue      # 指标格第 4 列状态区

`OperationLogPanel` 支持 `show-overview-header`（部署单元/环境「操作记录」Tab 启用），与上述 Shell 对齐。前端规约见 `.cursor/skills/detail-tab-overview/SKILL.md`。
├── k8s/
│   ├── K8sDeploymentConfigView.vue
│   ├── K8sDeploymentConfigEdit.vue
│   ├── K8sDeploymentVisualForm.vue
│   ├── K8sDeploymentYamlEditor.vue   # 多文档：Deployment + Service
│   └── k8sWorkloadLabels.js          # 可视化文案（catalog 可后续下沉）
├── vm/
│   ├── VmInstanceGroupConfigView.vue
│   ├── VmInstanceGroupConfigEdit.vue
│   ├── VmInstanceGroupVisualForm.vue
│   └── VmInstanceGroupYamlEditor.vue
└── aws/
    ├── LambdaConfigView.vue / LambdaConfigEdit.vue
    └── CfnStackConfigView.vue / CfnStackConfigEdit.vue
```

### 5.2 解析注册表

```js
// resolvePanel(platform, kind) → { View, Edit, catalogKey }
const REGISTRY = {
  'k8s:deployment': { View: K8sDeploymentConfigView, Edit: K8sDeploymentConfigEdit },
  'k8s:statefulset': { View: K8sDeploymentConfigView, Edit: K8sDeploymentConfigEdit },
  'vm:instance_group': { View: VmInstanceGroupConfigView, Edit: VmInstanceGroupConfigEdit },
  'aws:lambda': { View: LambdaConfigView, Edit: LambdaConfigEdit },
  'aws:cfn_stack': { View: CfnStackConfigView, Edit: CfnStackConfigEdit },
}
```

未注册组合：空态卡片 +「该平台部署配置编辑器开发中」+ 只读 JSON（`workload_spec` / `exposure`）。

### 5.3 展示 vs 编辑

| 场景 | 形态 | 路由 |
|------|------|------|
| 详情 Tab 默认 | **View**（紧凑卡片分块） | 留在 `DeployUnitDetailPage` |
| 点击「编辑部署配置」 | **Edit**（全屏或独立页） | `/ops/deploy-units/:id/workload-config/edit` |

> `WorkloadConfigViewShell` 嵌在 `detail-tabs-card` 内，**禁止**再包 `page-panel`（避免卡片套卡片，见 detail-page-hero 规约）。

> 复杂表单遵循 `independent-form-page` 规约：编辑不用小 Modal，用独立页或全宽 Drawer（≥720px）。

---

## 6. 双模式：可视化 ↔ YAML

### 6.1 模式切换（View / Edit 均支持）

```text
┌──────────────────────────────────────────┐
│ [ 可视化 ] [ YAML ]          档案条 ▸      │
├──────────────────────────────────────────┤
│  （当前模式内容区）                        │
├──────────────────────────────────────────┤
│ 校验状态 · 上次校验时间    [校验配置] [保存] │
└──────────────────────────────────────────┘
```

- 切换模式前：若有未保存修改 → 确认（避免丢稿）  
- **YAML → 可视化**：解析成功才允许切；失败提示「请先修正 YAML」  
- **可视化 → YAML**：由后端或前端 `renderManifest()` 生成（带注释头说明自动生成字段）

### 6.2 可视化模式（K8s Deployment — P0）

面向**无 K8s 经验开发**，区块与术语：

| 区块 | 产品文案 | 技术映射 |
|------|----------|----------|
| 运行规模 | **同时运行几台** | `spec.replicas` |
| 运行包 | **软件版本（镜像）** | `containers[].image` ← `workload_spec.artifact_*` |
| 机器配置 | **每台占用资源** | `requests/limits` cpu/memory |
| 启动命令 | **启动方式**（可折叠高级） | `command` / `args` |
| 对外访问 | **是否对外提供服务** | `ExposureSpec` + Service type/ports |
| 健康检查 | **就绪 / 存活**（开关 + 路径/端口，路径留空为 `/healthz`） | 与服务 `health_check` 共用一条探测路径；见 README「访问入口与探测」 |

**文案原则**：界面不出现 Deployment/ReplicaSet/Pod（除 YAML 模式）；帮助文案用「机器」「实例」「对外地址」。

### 6.3 YAML 模式（K8s — P0）

- 编辑器：复用 `YamlCodeEditor.vue`，`minHeight: 480`，`format: yaml`  
- **多文档**：工作负载（Deployment / StatefulSet）| 访问（Service）；Ingress 类型时增加第三 Tab「域名入口」  
- 客户端：`lintK8sManifestDocuments` 结构校验（必填字段）+ 服务端 dry-run  
- 只读区显示：当前集群 Facility、Namespace（来自 `unit.target`）

---

## 7. 校验与保存闸门

### 7.1 两阶段校验

```text
用户点击「校验配置」
    │
    ├─① 客户端：YAML 语法 / 可视化表单 rules
    │
    └─② 服务端：POST .../workload-config/validate
              ├─ 解析 manifests
              ├─ 与 DeployUnit 身份对齐（name/namespace/labels）
              └─ K8s API dry-run（见下）
    │
    ▼
校验通过 → 「保存」按钮可用（校验结果缓存 15min 或内容 hash 变化则失效）
```

### 7.2 K8s dry-run（服务端）

`POST /deploy_unit/{id}/workload-config/validate`

```json
{
  "mode": "yaml | visual",
  "documents": [
    { "kind": "Deployment", "yaml": "..." },
    { "kind": "Service", "yaml": "..." }
  ],
  "workload_spec": { },
  "exposure": { }
}
```

实现要点：

1. 用单元 `target.facility_ref` 取 kubeconfig（已有 kube 包）  
2. `apps/v1 Deployment` + `v1 Service` → `Create(..., DryRun: All)` 或 SSA `Patch(..., DryRun: Server)`  
3. 返回结构化错误：`{ field, message, doc_kind, line? }`  
4. **未配置集群凭证**：降级为 schema + 命名规则校验，UI 明示「未连接集群，仅做静态校验」

保存接口 `PUT /deploy_unit/{id}/workload-config` **要求** `validation_token`（校验通过签发、短期有效）。

### 7.3 保存后

- 写回 `workload_spec` / `exposure` / `kind_spec.manifests`（见 §8）  
- 发 `deploy_unit.updated` 审计  
- **不自动部署**；若 `current ≠ live` 类提示在应用配置已有，此处仅提示「变更已保存，请通过快速部署生效」

---

## 8. 数据模型（后端）

### 8.1 现有字段（继续为事实源）

| 字段 | 用途 |
|------|------|
| `workload_spec` | 副本、制品、平台扩展 `kind_spec` |
| `exposure` | 访问声明（Pipeline 落实 Service/Ingress） |
| `target` | 集群/NS/主机组（投放冻结字段，部署配置只读展示） |
| `deploy_spec_id` / `spec_profile` | 关联环境规格模板（可视化可「从规格填充」） |

### 8.2 扩展 `kind_spec`（K8s）

```json
{
  "manifest_mode": "visual | yaml | hybrid",
  "manifests": {
    "deployment": "apiVersion: apps/v1\nkind: Deployment\n...",
    "service": "apiVersion: v1\nkind: Service\n..."
  },
  "resources": { "cpu_request": "100m", "memory_request": "256Mi", ... },
  "probes": { "liveness": { "enabled": true, "path": "/health" } }
}
```

- **visual 保存**：写结构化字段 + `renderManifest()` 同步 `manifests`  
- **yaml 保存**：以 `manifests` 为准，`parseManifest()` 回写 `replicas` / `exposure` 等可提取字段  
- 冲突策略：**用户当前模式为准**；切换模式时显式合并

### 8.3 API 清单（新增）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/deploy_unit/{id}/workload-config` | 聚合期望态 + 渲染后 manifests + 模式 |
| PUT | `/deploy_unit/{id}/workload-config` | 保存（需 `validation_token`） |
| POST | `/deploy_unit/{id}/workload-config/validate` | dry-run，返回 token |
| POST | `/deploy_unit/{id}/workload-config/render` | visual → yaml 预览（可选） |
| GET | `/deploy_unit/catalog` | 增加 `workload_config_modes`, `k8s_visual_sections` 文案 |

---

## 9. K8s Deployment 展示组件（View）

只读分块（无模式切换也可看）：

```text
┌─ 运行规模 ──────────────────────  2 台 ─────────┐
├─ 运行包 ─────────────────────── devops-server:latest
├─ 机器配置 ───────────────────── 0.5 核 · 512Mi（每实例）
├─ 对外访问 ───────────────────── 已开启 · 集群内 80→8080
└─ [ 编辑部署配置 ]
```

- 与运行面概览 **不重复**：View 不显示健康/就绪（那是观测态）  
- 显示 **期望态** + 上次保存时间

---

## 10. 交互流（编辑）

```mermaid
sequenceDiagram
  participant U as 用户
  participant V as Visual/YAML Editor
  participant API as deploy_unit API
  participant K8s as 目标集群

  U->>V: 修改配置
  U->>V: 点击「校验配置」
  V->>API: POST workload-config/validate
  API->>K8s: DryRun Apply
  K8s-->>API: 成功 / 错误列表
  API-->>V: validation_token + errors
  alt 校验通过
    U->>V: 保存
    V->>API: PUT workload-config + token
    API-->>V: 200
    V-->>U: Toast + 返回详情
  else 校验失败
    V-->>U: 错误定位到字段/YAML 行
  end
```

---

## 11. 视觉与布局规约

- 遵循 `detail-page-hero`、`brand-theme`（白壳 + 紫色强调）、`ui-square`  
- 模式切换：`a-radio-group type="button"`，直角  
- YAML 区：浅灰画布 `#F7F8FA`，等宽字体，错误行 gutter（已有 lintGutter）  
- 校验结果：折叠面板，错误项可点击跳到 YAML 行 / 可视化字段  
- 保存栏：**sticky bottom** 于编辑页，主按钮 disabled 时 Tooltip 说明「请先校验通过」（`disabled-button-reason`）

---

## 12. 分期落地

| 阶段 | 内容 |
|------|------|
| **P0** | 运行面概览改为 3 行；Tab 改名 `workload`；K8s Deployment View + Edit；YAML + 可视化；validate dry-run；保存闸门 | **已完成** |
| **P0.5** | Service / Exposure 与 YAML 双向同步；模式切换确认；`deploy_spec` 填充；清理详情页 Exposure Modal | **已完成** |
| **P1** | StatefulSet；Ingress 文档；客户端结构 schema lint；健康检查可视化 | **已完成** |
| **P2** | VM `instance_group` 独立 View/Edit；VmInstanceGroup YAML；静态校验 | **已完成** |
| **P3** | AWS Lambda + CloudFormation Stack；JSON 声明编辑 | **已完成** |

---

## 13. 验收标准

1. 运行面概览在 1080p 下 **不超过 3 行文本**（不含按钮行），诊断详情仅通过弹窗展开。  
2. `k8s/deployment` 单元 **不显示** 混排 VM 字段；未支持平台有友好空态。  
3. YAML 模式编辑器高度 ≥480px，语法错误即时提示。  
4. 集群可达时，保存前 **必须** dry-run 通过；不可达时静态校验 + 明确降级文案。  
5. 可视化模式文案不出现 Deployment/ReplicaSet（YAML 模式除外）。  
6. 编辑为独立页/大 Drawer，保存后回到详情 `?tab=workload`。  
7. 与应用配置 Tab 无字段重复（env/file 只在应用配置）。

---

## 14. 代码索引（规划）

| 层 | 路径 |
|----|------|
| 设计 | 本文 |
| 概览组件 | `web/src/components/DeployUnitWorkloadOverviewCard.vue` |
| 详情页 | `web/src/pages/ops/DeployUnitDetailPage.vue` |
| 编辑页 | `web/src/pages/ops/DeployUnitWorkloadConfigEditPage.vue`（新建） |
| 后端 validate | `server/mdeploy/deploy_unit/impl/workload_config.go`（新建） |
| K8s dry-run | `server/pkg/kube/manifest_validate.go`（新建） |
| 创建向导复用 | `DeployUnitConfigFields.vue` / `useDeployUnitFormFields.js` 与详情编辑共享 render/parse |
