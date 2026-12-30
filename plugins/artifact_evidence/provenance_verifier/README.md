# provenance_verifier — SLSA/in-toto provenance 验签 Job

读取 in-toto Statement（predicateType = `https://slsa.dev/provenance/v1`）和 Vault Transit 签名，
调 `/v1/transit/verify/{key}` 验证；只有 Vault 验签通过且 subject sha256 与 artifact digest 一致，
才上报 `PluginEvidence`（schema `devsecops/provenance@v1`, metrics.verified=true）。

环境变量：`attestation_path`、`signature`（或 `signature_path`）、`VAULT_ADDR`、`VAULT_TOKEN`、
`VAULT_TRANSIT_KEY`（默认 `shipdeck-provenance`）；公共 `server_url / api_token / artifact_id / digest`。

本地是固定 dev key（Vault Transit），不是 cosign/keyless。注册 manifest 时 metrics 应包含
`verified` (bool)、`subject_digest`、`predicate_type`、`builder_id`、`build_type`；quality rule 的
`require_gate_passed=true` 会检查 `verified`。未通过验签时仍上报 verified=false，然后 Job exit 1。
