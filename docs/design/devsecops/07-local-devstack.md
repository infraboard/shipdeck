# DevSecOps 本地默认栈 Runbook（2026-12-31）

> 这是本地开发 / 联调默认，不是生产部署手册。所有平台操作走 API，Kubernetes 用只读 kubectl；
> `kubectl create --dry-run=client` 只用于 schema 校验，不用 `kubectl apply`。

## 依赖与入口

- MySQL `127.0.0.1:3306`（库 `go20`）/ Redis / NATS
- Vault dev `127.0.0.1:8200`，token `devops-root`（本地）
- Docker MinIO `dev-minio-1` 9000；Kubernetes 另有 `shipdeck-minio`（设施 `shipdeck-minio-shipdeck-minio`, 127.0.0.1:29000）
- 本地 Registry `127.0.0.1:5001`
- Kubernetes `docker-desktop` context；`shipdeck-system` namespace 有 `shipdeck-agent`
- server 启动：`go run ./server start -f server/etc/application.toml`；前端 `make run-web` (5173)

**本地 object storage 默认**：dev 环境的 `shipdeck-minio` 设施（29000）；它要求 bucket `shipdeck-reports` 存在。
test 环境的旧 `dev-minio` 设施当前 credential secret `fde9e10d-...` 在 `mflow_secrets` 没有元数据，先不要用。
本机 bucket 已建好（经 MinIO S3 API）。

## 1. OPA / Rego（monitor 默认）

```bash
./server/scripts/devsecops-opa-up.sh          # OPA :18181; policy deploy/devsecops/opa/gate.rego
SHIPDECK_OPA_URL=http://127.0.0.1:18181 SHIPDECK_OPA_MODE=monitor \
  go run ./server start -f server/etc/application.toml
```

- stage gate 的 `gate_snapshot.items[].policy_monitor` 记录 OPA 决策；
- 决策写 `PolicyDecision` 账本（engine=opa, action=apprelease.stage.gate）；
- 默认 monitor 不阻断；`SHIPDECK_OPA_MODE=enforce` 才让 deny/needs_approval 阻断。
- 本地 OPA 1.23.3；`docker run --rm -v deploy/devsecops/opa:/policies:ro openpolicyagent/opa:latest test /policies` 3/3 PASS。

## 2. OIDC：Kubernetes SA -> Vault JWT -> ShipDeck Runtime Token

```bash
./server/scripts/devsecops-k8s-oidc-setup.sh   # 本地 Vault JWT auth/policy/role
```

在 Kubernetes `shipdeck-system` 的 `shipdeck-agent` SA 上创建测试 token：

```bash
kubectl -n shipdeck-system create token shipdeck-agent --audience=shipdeck --duration=10m
```

- 持久 binding（管理 API 需要登录 + `service_account:manage`）：
  - `GET/POST /api/devops-server/v1/namespace/{nsId}/service_accounts/{saId}/workload_identities`
  - `DELETE .../workload_identities/{bindingId}`
- 兑换（JWT 即凭证，无平台登录）：
  `POST /api/devops-server/v1/namespace/{nsId}/service_accounts/{saId}/workload_token`
  body：`{"jwt":"...","scopes":["ai.assistant:read"],"ttl_second":600}`
- 兑换验证：Vault JWT auth → sub → 数据库 enabled binding → scopes subset 校验 → IssueRuntimeToken；
  Vault login token 用完即 revoke。`SHIPDECK_OIDC_WORKLOAD_BINDINGS` JSON 只作本地 fallback。
- 本地实测：namespace 1 / SA 9 绑定 `system:serviceaccount:shipdeck-system:shipdeck-agent` 后 exchange 200；
  删除 binding 后同 JWT 403；非法 JWT 401。

## 3. MinIO + PluginEvidence + SBOM 索引

- dev 环境 object storage：`shipdeck-minio`（29000），bucket `shipdeck-reports`（已建）。
- 临时制品走 API，申请 upload-url（kind=plugin, digest, filename），PUT，然后 ReportEvidence 带 reports raw_ref。
- 证据上报后会自动建 SBOM components 索引；`GET /artifact/sbom-components?artifact_id=` 返回 total。
- 已实测 200 → PUT 200 → report-url GET 200 → total=1 → 删除临时制品清理。
- 注意：上传到 MinIO 的 smoke 对象未单独清理；删除制品会清证据/报告行与 SBOM 索引，不保证清对象。

## 4. IaC plan -> guard -> apply

- `iac_plan_normalizer` Job：Trivy config JSON + 可选 plan JSON → schema `devsecops/iac_plan@v1` metrics（critical/high/.../plan_digest/plan_changes/target）。
- 核心预检：`POST /artifact/{id}/iac-apply-check`，body `{"plan_digest":"sha256:..."}`；校验最新 iac_plan plugin evidence + 质量门禁 blocked。
- `iac_apply_guard` Job：调该预检；allowed=true 才 exit 0；把它设为 pipeline 中 apply 任务的前置依赖。
- **尚未**在正式 pipeline 模板强制 guard 依赖；绕过 guard 直接 apply 仍是缺口。

## 5. Provenance：Vault Transit dev key + SLSA statement

```bash
python3 server/scripts/devsecops-provenance-vault-smoke.py
```

- Vault Transit key `shipdeck-provenance`，ed25519；in-toto Statement predicate `https://slsa.dev/provenance/v1`。
- `provenance_verifier` Job：用 `attestation_path` + signature 调 Vault Transit verify，metrics verified=true → schema `devsecops/provenance@v1`。
- 本地已用真实 Vault 签名做 verifier dry-run；未注册 quality rule 默认要求；不是 cosign keyless。

## 6. Runner / egress

- 模板：`deploy/devsecops/runner/plugin-job.example.yaml`、`egress.example.yaml`。
- Kubernetes Job，projected SA token audience=shipdeck 600s，non-root/read-only/drop caps；`kubectl create --dry-run=client` 已校验。
- 没有 apply；用平台 Job dispatch / pipeline API 创建；Docker Desktop CNI 可能不执行 NetworkPolicy，真实验证需 kind+Calico。

## 本地已验证的自动化命令

```bash
go test ./...                                 # 核心测试
go vet ./server/...                           # 至少相关包
npm --prefix web run type-check
npm --prefix web run build-only
docker run --rm -v deploy/devsecops/opa:/policies:ro openpolicyagent/opa:latest test /policies
```

## 仍待平台强制接线（整体 review 未通过）

1. OPA 默认仍是 monitor；enforce 需显式 `SHIPDECK_OPA_MODE=enforce`，未跑真实发版 E2E。
2. pipeline 未强制「apply 依赖 iac_apply_guard」；runner Job 尚不能由平台 API 自动创建。
3. provenance 是 Vault Transit 固定 dev key，不是 cosign keyless；默认质量规则不要求它。
4. 浏览器 UI / Job 容器 / 完整发版单 E2E 未做；插件 job catalog 导入未完成。
5. production OIDC -> 云 STS、密钥轮换、审计告警/生产策略未定义。
