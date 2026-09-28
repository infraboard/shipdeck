# 开通「项目智能体」

> 设计：[AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md) §3  
> 扩权：[AI_AGENT_AUTHZ_DESIGN.md](./AI_AGENT_AUTHZ_DESIGN.md)  
> 空间资源：[TEAM_AI_PROFILE_DESIGN.md](./TEAM_AI_PROFILE_DESIGN.md)（空间 AI 资源中心，待落地）  
> 默认起步角色：内置 `ai_reader`（「AI 只读」）

用于 **Cursor / GitHub Copilot / Codex / Claude Desktop / 告警入站 / ChatOps** 等 **Agent 客户端** 的项目机器身份。  
**不要**把该 API Key 写进浏览器或页内助手；页内助手走用户会话。

> 升档：**不要**整包绑 `biz_dev` / `biz_test` / `biz_ops`（含 chat / Secret / 自管 SA，平台硬禁）。  
> 在创建页 **多选 AI curated 角色** 即可；同权主备再发多把 Key。

## 能力阶梯（内置角色）

| 档位 | 角色 | 典型用途 |
|------|------|----------|
| L0 | `ai_reader` | 只读拉语境 / MCP（**默认推荐**） |
| L1 | `ai_knowledge_writer` | 写运维知识 |
| L2 | `ai_dev_definer` | 应用 / 流水线 / Job **定义写**（无 run） |
| L2r | `ai_dev_runner` | L2 + 触发跑批 |
| Lt | `ai_tester` | 测试向只读 + 可跑批核验（无发布写） |
| L3 | `ai_ops` | 发布 / 部署 / 实例 / 网关 / 流量写（高危） |
| Ld | `ai_debug` | **默认关**。`[ai_agent] debug=true` 后由系统管理员绑定。CI+CD 写包 + 环境/设施只读；未标 OpenAPI 的非硬禁路由可调。高危仍走审批票。 |

硬禁能力见 catalog `agent_hard_ban_perms`（Secret / 自管 SA / `ai.assistant:chat` / `*`）。

本地联调打开 Debug：

```toml
[ai_agent]
  debug = true
```

生产部署不要配此项，或显式 `debug = false`。重启后 `GET /assistant/catalog` 的 `agent_debug_enabled` 为 false，残留 `ai_debug` 角色不生效。

## L1：写空间知识（摘要）

| 步骤 | 说明 |
|------|------|
| 1 | AI Tab → 开通 / 编辑智能体 → 勾选 **AI 知识写手**（`ai_knowledge_writer`） |
| 2 | 签发 API Key（scopes ⊆ SA，须含 `ai.knowledge:manage`） |
| 3 | MCP 配置可不变；`search_openapi` 确认 knowledge 写接口 `granted` |
| 4 | Agent 客户端 / 脚本直调 `POST /ai_knowledge`、`DELETE /ai_knowledge/{id}`（已对 Key 开放 + 审计） |

详见 [mcp/MCP.md](./mcp/MCP.md)。

## 步骤（控制台）

1. 以 **空间管理员**（`ns_admin`）或具备 `mcenter.service_account:manage` 的身份进入目标空间。  
2. **AI / 助手** → **开通智能体**（或「再开一类」）。  
3. **绑定角色**：默认预选 `ai_reader`；按需多选 L1～L3 / Lt。**AI Debug（Ld）**：先开 `[ai_agent] debug=true`，再由系统管理员勾选；空间档位策略管不到它。  
4. 有写/跑能力时按提示输入空间 code 确认。  
5. **进入智能体工作台 → 签发 API Key**（名称/开放只读 scopes 已预填）。Debug 模式下运行时忽略 Key scopes 裁剪，不必为走 CD 重签。  
6. 按该智能体 **目标客户端**（创建时选定）的定制引导写入本机 MCP（工作台只展示一篇文档）；Key 勿提交仓库。  
   本地 Vite 开发时 `SHIPDECK_BASE_URL` 用后端地址（默认 `http://127.0.0.1:8080`）。

## 调用约定

- Base：`/api/devops-server/v1`  
- 鉴权：`Authorization: Bearer <api_key>`  
- **自检**：`GET /assistant/catalog`；`search_openapi` 带 `granted` / `required_approval`  
- 组装语境：`POST /assistant/context-pack`  
- **禁止**：`POST /assistant/chat` 对 API Key 开放  
- **MCP**：见 [mcp/MCP.md](./mcp/MCP.md)

## 运维注意

- 重启服务后内置角色 / 权限包由 Ensure 同步。  
- 高危写若标了 `required_approval`，调用先进执行审批，再带 ticket 重放。  
- 审计：SA + Key；`via=mcp` / OpenAPI 直调均可回溯。
