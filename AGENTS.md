# Shipdeck 工程约定

---

# 调试与运维铁律（**硬约束** ✓，用户明确要求）

1. **一切变更只走平台 API** ✓
   - 组件安装：`POST /system_component/{id}/install` ✓
   - 配置发布：`POST /deploy_config/publish` ✓（发布后须经**平台部署流程**才"上线" ✓）
   - 部署：平台部署流程 / 组件安装内部路径 ✓（**不要**自己调 `POST /service_deploy` 硬塞制品 ✗）
   - 部署单元 / 密钥 / 发布单 / 设施：一律走对应 API ✓
2. **k8s 只读** ✓：`kubectl get/describe/logs/exec` 仅用于**核验事实** ✓；
   **绝对禁止**用 `kubectl apply/delete/patch/scale/rollout` 去变更 ✗。
3. **为什么**（真实代价 ✓）：直接动 k8s 会让平台的**台账与集群实际脱节** ✗ ——
   「期望 Release / 线上 Release / 同步状态」「已改配置未部署」「已发布未上线」等状态全部失准 ✗，
   网络/存储/配置注入/健康检查都在平台侧闭环 ✓ ⇒ 平台关联功能随之出问题 ✓。
4. **每个平台调用都要读响应体的 `code`/`reason`** ✓ —— 只看 HTTP 状态码会误判 ✓
   （真实踩到：令牌过期 2.8 小时 ✗，而我因为没读 body 误判了半小时 ✓）。
5. **平台已有约定优先** ✓：`${secret:name}` / `${secret:name.metadata.key}` ✓、`EnvEntry` ✓、
   `FILE_FORMAT_*`（按扩展名推导 ✓）、组件目录不变量用例 ✓ —— **不要自己发明写法** ✗。

---

## 与 `.cursor/` 规范的关系（同一套，勿漂移 ✓）

本仓库的 AI 规范统一放在 **`.cursor/`**（Cursor 历史沉淀 ✓），`AGENTS.md` 只做入口指引：

| 文件 | 管什么 |
|---|---|
| `.cursor/rules/holistic-product-design.mdc` | **产品设计**：先 IA 后实现、一职责一入口、禁补丁式堆功能 ✓ |
| `.cursor/rules/shipdeck-delivery-discipline.mdc` | **交付纪律**：只走平台 API（k8s 只读）、先读再改、每步验证（单元+功能+真实调试）✓ |
| `.cursor/skills/*/SKILL.md` | 具体界面/模块的既定做法（16 个：backend-catalog、agent-env-field、ui-* …）✓ |

**改规范请改 `.cursor/` 下的文件** ✓；本文件只保留"环境/调试铁律"摘要，避免两份并行维护 ✗（这正是纪律第 1 条 ✓）。
