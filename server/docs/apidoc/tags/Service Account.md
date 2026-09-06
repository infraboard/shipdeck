## Service Account

机器身份与 API Key：创建服务账号、签发/吊销密钥、scopes 与开放接口说明。

### 应用层加密（MLE）

敏感 OpenAPI 可用 JWE 密封下发/上传（`Accept-Sealed: jwe`、`secret_value_sealed`）。

- 控制台：API Key 详情 → **应用层加密** → **使用指南**
- 多语言客户端手册（静态页）：`/docs/api-key-mle.html`
- 设计与联调速查：仓库 `server/mcenter/API_KEY_MLE_DESIGN.md` §14
