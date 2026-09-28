# 贡献指南

感谢关注 **ShipDeck**。我们欢迎 Issue、文档、演示样例与代码贡献。

## 开发环境

- Go **1.26+**
- Node.js **22+**（控制台）
- Docker（MySQL / Redis / NATS / Vault / MinIO / Registry，见 [`docs/DEV_DEPS.md`](./docs/DEV_DEPS.md)）
- 配置见 `server/etc/application.toml`

```bash
make deps-up
make run-server
make run-agent
cd web && npm install && npm run dev
```

Go module：`github.com/infraboard/shipdeck`

## 分支与提交

1. 从 `main` 拉特性分支：`feat/...`、`fix/...`、`docs/...`
2. 保持改动聚焦；避免无关格式化大爆炸
3. 提交信息说明 **为什么**，而非只罗列文件名
4. PR 请描述：动机、改动点、如何验证

## 代码约定

- **后端**：按域分包（`mcenter` / `flow` / `mdeploy` / `cmdb`），跨域禁止反向污染（例如 flow 不得依赖 mdeploy 的发版状态机实现细节以外的违规耦合——详见各包 README / DESIGN）
- **前端**：遵循仓库内 `.cursor/skills` 与 `web/src/styles` 的既有产品规约（直角、浅色紫强调、列表 Hero 等）
- **枚举 / 下拉**：业务选项走后端 catalog，避免前后端双份维护
- **AI 出口**：外部 Agent 走空间 SA + API Key + OpenAPI/MCP；禁止为助手旁路权限或把 Key 送进浏览器
- **密钥**：禁止把明文密钥、`.pem`、`*.dev.env` 提交进仓库（见 `.gitignore`）

## 测试

```bash
# 相关包单测
GOWORK=off go test ./server/flow/...

# 前端
cd web && npm run lint
```

涉及发布 / Agent 的改动，请尽量附带复现步骤或指向 [infraboard/examples](https://github.com/infraboard/examples) 演示应用。

## Issue 建议包含

- 期望行为 vs 实际行为  
- 版本 / 提交、部署方式（本地 / 容器）  
- 日志与最小复现  

## 行为准则

请保持友善、就事论事。不接受骚扰、人身攻击或恶意利用相关讨论。

## License

贡献默认以 [Apache License 2.0](./LICENSE) 授权。
