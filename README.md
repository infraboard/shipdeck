# ShipDeck

Self-hosted delivery control plane: identity, CI pipelines, progressive release (canary / blue-green / gray), and outbound agents — **build runs here, release ships here**.

自托管研发交付控制面：身份授权 · 流水线构建 · 灰/蓝绿/金丝雀放量 · 出站 Agent。流水线负责「跑」，发布状态机负责「发」。

## Domains

| Domain | Path | Role |
|--------|------|------|
| Identity & authz | `server/mcenter` | Session / PAT / Service Account · API Key |
| Delivery pipeline | `server/flow` | Job · Template · Pipeline DAG · Artifact · Application |
| Release & traffic | `server/mdeploy` | DeployUnit · Session/Program · APISIX |
| CMDB | `server/cmdb` | Env · Facility |
| Edge agent | `agent` | Outbound WebSocket · task runners |
| Console | `web` | Vue + Arco admin UI |

## Quick start

```bash
# Server
make run-server   # or: go run ./server start -f server/etc/application.toml

# Agent
make run-agent

# Web
cd web && npm install && npm run dev
```

Go module: `github.com/infraboard/shipdeck`

## Demo apps

See [`docs/examples`](./docs/examples) for no-DB sample services used in full release scenario drills (`demo-shop-web`, `demo-order`, …).

## Docs

- [产品说明](./docs/产品说明.md)
- Architecture diagrams under [`docs/archify`](./docs/archify)

## License

See repository license / organization policy.
