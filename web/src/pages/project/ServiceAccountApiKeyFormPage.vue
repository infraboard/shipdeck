<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">
              {{
                isEdit
                  ? isAgentSa
                    ? '调整智能体 Key 能力'
                    : '调整 API Key 能力'
                  : isRuntime
                    ? '签发 Runtime Token'
                    : isAgentSa
                      ? '签发智能体 Key'
                      : '创建 API Key'
              }}
            </h1>
            <a-tag color="arcoblue" size="medium">Service Account</a-tag>
            <a-tag v-if="saName" color="purple" size="medium">{{ saName }}</a-tag>
            <a-tag v-if="isAgentSa && !isRuntime" color="purple" size="medium">项目智能体</a-tag>
            <a-tag v-if="isRuntime" color="orangered" size="medium">短时票</a-tag>
          </div>
          <p class="detail-hero-desc">
            <template v-if="isEdit">
              调整已签发 Key 的能力范围；明文与有效期不变，MCP / CI 无需更换令牌。勾选「查看 Job」等开放只读项后保存即可。
            </template>
            <template v-else-if="isRuntime">
              为本次 Pipeline / Job 签发短时 Bearer（≤60 分钟），用于调用开放 HTTP API；
              不要替代长期 API Key，也不要注入到 Agent 环境变量长期保存。
            </template>
            <template v-else-if="isAgentSa">
              为本机
              {{ agentClientLabel(options?.service_account?.agent_client) || '目标客户端' }}
              签发 Key：已预填名称与开放只读 scopes，确认后即可创建；明文只展示一次，写入本机
              MCP，勿提交仓库。
            </template>
            <template v-else>
              为自动化（CI / 脚本）签发机器凭证：按最小权限勾选 scopes，仅可调用对 API Key 开放的接口。
              开放接口可跳转 API Doc 查看请求参数与响应。
            </template>
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button
            v-if="apiDocUI"
            @click="openApiDoc()"
          >
            API Doc
          </a-button>
          <a-button @click="goBack">取消</a-button>
          <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
            <span class="disabled-btn-wrap">
              <a-button type="primary" :disabled="true">{{ primaryActionLabel }}</a-button>
            </span>
          </a-tooltip>
          <a-button
            v-else
            type="primary"
            :loading="submitting"
            @click="openConfirm"
          >
            {{ primaryActionLabel }}
          </a-button>
        </div>
      </section>

      <div v-if="options" class="detail-body apikey-form-layout">
        <div class="form-card page-panel apikey-main">
          <a-alert type="info" show-icon class="apikey-alert">
            <template v-if="isEdit">
              仅调整 scopes / 名称；明文令牌不变。保存后 Agent 可用 get_my_capabilities 看到新能力；建议重选「全部开放只读」以包含「查看 Job」。
            </template>
            <template v-else-if="isRuntime">
              Runtime Token 不落长期 Key 列表；Scopes 必须是该服务账号角色能力的子集。
            </template>
            <template v-else-if="isAgentSa">
              已按「开放只读」预选 scopes（⊆ 本智能体角色）。需要写知识 / 跑流水线等时再改档位或增选；勿勾选交付/运维密钥同步。
            </template>
            <template v-else>
              Scopes 必须是该服务账号角色能力的子集。勾选写能力（run / manage / write）前请确认 CI
              确需变更资源；推荐先用「开放只读」预设起步。
            </template>
          </a-alert>

          <a-form :model="form" layout="vertical" class="apikey-form">
            <h3 class="section-title">基本信息</h3>
            <a-form-item v-if="!isRuntime" label="名称" required>
              <a-input
                v-model="form.name"
                :placeholder="isAgentSa ? '如 cursor-mcp / copilot-key' : '如 github-actions / sync-artifacts'"
                allow-clear
                :max-length="64"
              />
              <template #extra>
                <template v-if="isAgentSa">
                  已按目标客户端预填；用于列表区分多把 Key，可改。
                </template>
                <template v-else>用于列表识别来源，建议与 CI Job / 脚本名一致。</template>
              </template>
            </a-form-item>

            <a-form-item v-if="!isRuntime && !isEdit" :label="'有效期'" required>
              <div class="expire-cards">
                <button
                  v-for="opt in expireOptions"
                  :key="String(opt.value)"
                  type="button"
                  class="expire-card"
                  :class="{ 'is-active': form.expire_days === opt.value }"
                  @click="form.expire_days = opt.value"
                >
                  <span class="expire-card-title">{{ opt.label }}</span>
                  <span class="expire-card-desc">{{ opt.desc }}</span>
                </button>
              </div>
            </a-form-item>
            <a-form-item v-else-if="isRuntime" label="TTL" required>
              <div class="expire-cards">
                <button
                  v-for="opt in runtimeTtlOptions"
                  :key="String(opt.value)"
                  type="button"
                  class="expire-card"
                  :class="{ 'is-active': runtimeTtlSecond === opt.value }"
                  @click="runtimeTtlSecond = opt.value"
                >
                  <span class="expire-card-title">{{ opt.label }}</span>
                  <span class="expire-card-desc">{{ opt.desc }}</span>
                </button>
              </div>
            </a-form-item>
            <a-alert v-else-if="isEdit" type="normal" show-icon class="apikey-alert">
              有效期与明文令牌保持不变；若需换密钥请用列表「轮换」。
            </a-alert>

            <template v-if="!isRuntime && !isAgentSa && !isEdit">
              <h3 class="section-title">同步为交付密钥（可选）</h3>
              <a-form-item label="同步 Secret">
                <a-tooltip :content="syncDenyReason" :disabled="!syncDenyReason">
                  <span class="disabled-btn-wrap">
                    <a-switch
                      v-model="form.sync_to_secret"
                      :disabled="!!syncDenyReason"
                      @change="onSyncToggle"
                    />
                  </span>
                </a-tooltip>
                <template #extra>
                  <span v-if="syncDenyReason">{{ syncDenyReason }}</span>
                  <span v-else>
                    默认关闭。开启后将同一份明文加密写入交付域密钥（L3 + 空白名单），供 Job
                    经 AccessPolicy 注入；鉴权真源仍是 API Key 哈希。
                  </span>
                </template>
              </a-form-item>
              <template v-if="form.sync_to_secret">
                <a-alert type="warning" show-icon class="apikey-alert">
                  将把 API Key 明文加密写入交付密钥，可被授权 Job 注入运行环境。长期 Key
                  进入 Agent 会扩大泄露面；临时调用请优先用 Runtime Token。
                </a-alert>
                <a-form-item label="风险确认" required>
                  <a-checkbox v-model="form.sync_ack">
                    我已了解风险，确认同步为交付密钥（L3，须另行授权 Job）
                  </a-checkbox>
                </a-form-item>
                <a-form-item label="预览 Secret 名">
                  <code>{{ previewSecretName }}</code>
                  <template #extra>冲突时后端会自动加后缀；创建后须在访问策略中授权 Job。</template>
                </a-form-item>
              </template>

              <h3 class="section-title">同步为运维密钥（可选）</h3>
              <a-form-item label="同步 ops Secret">
                <a-tooltip :content="syncDenyReason" :disabled="!syncDenyReason">
                  <span class="disabled-btn-wrap">
                    <a-switch
                      v-model="form.sync_to_ops_secret"
                      :disabled="!!syncDenyReason"
                      @change="onSyncOpsToggle"
                    />
                  </span>
                </a-tooltip>
                <template #extra>
                  <span v-if="syncDenyReason">{{ syncDenyReason }}</span>
                  <span v-else>
                    独立开关，默认同关闭。写入运维域（domain=ops），供部署配置 / 设施 / 模板经授权注入；勿与交付密钥混用。
                  </span>
                </template>
              </a-form-item>
              <template v-if="form.sync_to_ops_secret">
                <a-alert type="warning" show-icon class="apikey-alert">
                  运维密钥可进入部署配置与设施探针路径。长期平台 Key
                  进入运维面同样扩大泄露面；仅在确需配置侧调开放 API 时开启。
                </a-alert>
                <a-form-item label="风险确认" required>
                  <a-checkbox v-model="form.sync_ops_ack">
                    我已了解风险，确认同步为运维密钥（L3，须另行授权设施/配置资源）
                  </a-checkbox>
                </a-form-item>
                <a-form-item label="预览 Secret 名">
                  <code>{{ previewOpsSecretName }}</code>
                  <template #extra>名称后缀 _ops；创建后在运维密钥访问策略中授权。</template>
                </a-form-item>
              </template>

              <h3 class="section-title">应用层加密（可选）</h3>
              <a-form-item label="启用 MLE">
                <a-switch v-model="form.enable_encryption" @change="onEncToggle" />
                <template #extra>
                  创建后由浏览器生成密钥对（RSA 或 ECDH P-256）：仅公钥上传，私钥立即下载。用于
                  <code>POST /secret/{'{id}'}/resolve</code> 等敏感下发密封（Accept-Sealed: jwe）。不替代 mTLS。
                  <a href="/docs/api-key-mle.html" target="_blank" rel="noopener noreferrer">多语言使用指南</a>
                </template>
              </a-form-item>
              <template v-if="form.enable_encryption">
                <a-alert type="info" show-icon class="apikey-alert">
                  私钥丢失不可找回；服务端永不托管私钥。请与 Bearer Token 同等安全保管。
                </a-alert>
                <a-form-item label="密钥算法">
                  <a-radio-group v-model="form.enc_alg" type="button" size="small">
                    <a-radio value="RSA-OAEP-256">RSA-OAEP-256（默认）</a-radio>
                    <a-radio value="ECDH-ES+A256KW">ECDH-ES P-256</a-radio>
                  </a-radio-group>
                  <template #extra>
                    ECDH 性能更好；Agent / 脚本需使用对应曲线私钥。平台请求加密仍为 RSA。
                  </template>
                </a-form-item>
                <a-form-item label="风险确认" required>
                  <a-checkbox v-model="form.enc_ack">
                    我确认私钥只保存在客户端，丢失后无法解密历史密文
                  </a-checkbox>
                </a-form-item>
                <a-form-item label="强制密封">
                  <a-checkbox v-model="form.force_sealed_sensitive">
                    该 Key 读敏感必须带 Accept-Sealed: jwe（禁止明文回落）
                  </a-checkbox>
                </a-form-item>
              </template>
            </template>

            <h3 class="section-title">场景预设</h3>
            <p class="section-lead">
              <template v-if="isAgentSa">
                已默认套用「开放只读」；升档写面时再换预设或勾选单项即可。
              </template>
              <template v-else>一键套用常见场景，仍可继续增删单个 scope。</template>
            </p>
            <div v-if="options.presets?.length" class="preset-grid">
              <button
                v-for="p in options.presets"
                :key="p.key"
                type="button"
                class="preset-card"
                :class="{ 'is-active': activePreset === p.key }"
                @click="applyPreset(p)"
              >
                <span class="preset-title">{{ p.label }}</span>
                <span class="preset-desc">{{ p.description }}</span>
                <span class="preset-meta">{{ p.scopes?.length || 0 }} 项能力</span>
              </button>
            </div>
            <a-empty v-else description="当前账号暂无可用预设（角色能力为空）" />

            <div class="scope-head">
              <h3 class="section-title">选择 Scopes</h3>
              <div class="scope-toolbar">
                <a-input-search
                  v-model="scopeKeyword"
                  allow-clear
                  placeholder="搜索名称或能力码"
                  style="width: 220px"
                />
                <a-checkbox v-model="onlyOpenAPI">仅看有开放接口</a-checkbox>
                <a-button @click="selectAllVisible">全选当前</a-button>
                <a-button @click="clearScopes">清空</a-button>
                <span class="scope-count">
                  已选 {{ form.scopes.length }} / {{ scopeItems.length }}
                </span>
              </div>
            </div>
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-alert
              v-if="hasWriteScopes"
              type="warning"
              show-icon
              class="apikey-alert"
            >
              <template v-if="isEdit">
                已勾选写操作能力。确认本智能体确需写面后再保存。
              </template>
              <template v-else-if="isAgentSa">
                已勾选写操作能力。高危接口仍走执行审批；确认本智能体档位确需写面后再创建。
              </template>
              <template v-else>
                已勾选写操作能力（run / write / manage / execute）。请确认 CI 确需变更资源，否则改用只读预设。
              </template>
            </a-alert>

            <div v-if="filteredGroups.length" class="scope-groups">
              <section
                v-for="group in filteredGroups"
                :key="group.domain"
                class="scope-group"
              >
                <header class="scope-group-head">
                  <h4>{{ group.label }}</h4>
                  <span>{{ group.items.length }} 项</span>
                </header>
                <div class="scope-rows">
                  <div
                    v-for="item in group.items"
                    :key="item.code"
                    class="scope-row"
                    :class="{
                      'is-active': form.scopes.includes(item.code),
                      'is-closed': !item.has_open_api,
                    }"
                    role="checkbox"
                    :aria-checked="form.scopes.includes(item.code)"
                    tabindex="0"
                    @click="toggleScope(item.code)"
                    @keydown.enter.prevent="toggleScope(item.code)"
                    @keydown.space.prevent="toggleScope(item.code)"
                  >
                    <a-checkbox
                      :model-value="form.scopes.includes(item.code)"
                      @click.stop
                      @change="() => toggleScope(item.code)"
                    />
                    <div class="scope-row-body">
                      <div class="scope-row-title">
                        <span class="scope-name">{{ item.display_name || item.code }}</span>
                        <a-tag v-if="item.sensitive" size="small" color="red">敏感</a-tag>
                        <a-tag
                          v-if="item.has_open_api"
                          size="small"
                          color="green"
                        >
                          {{ item.open_endpoint_count }} 个开放接口
                        </a-tag>
                        <a-tag v-else size="small">无开放接口</a-tag>
                      </div>
                      <code class="scope-code">{{ item.code }}</code>
                      <p class="scope-desc">{{ item.description }}</p>
                      <div v-if="item.open_endpoints?.length" class="scope-eps">
                        <a
                          v-for="(ep, idx) in item.open_endpoints"
                          :key="`${ep.method}-${ep.path}-${idx}`"
                          class="scope-ep"
                          :class="{ 'is-link': !!endpointDocURL(ep) }"
                          :href="endpointDocURL(ep) || undefined"
                          :target="endpointDocURL(ep) ? '_blank' : undefined"
                          :rel="endpointDocURL(ep) ? 'noopener noreferrer' : undefined"
                          @click.stop
                        >
                          <span class="scope-ep-method">{{ ep.method }}</span>
                          <code class="scope-ep-path">{{ ep.path }}</code>
                          <span v-if="ep.description" class="scope-ep-desc">{{ ep.description }}</span>
                          <span v-if="endpointDocURL(ep)" class="scope-ep-doc">文档</span>
                        </a>
                        <p
                          v-if="item.open_endpoint_count > item.open_endpoints.length"
                          class="scope-ep-more"
                        >
                          另有 {{ item.open_endpoint_count - item.open_endpoints.length }} 个接口，
                          <a
                            v-if="apiDocUI"
                            :href="apiDocUI"
                            target="_blank"
                            rel="noopener noreferrer"
                            @click.stop
                          >在 API Doc 中查看全部</a>
                          <template v-else>见 API Doc</template>
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </section>
            </div>
            <a-empty v-else-if="!loading" description="没有匹配的 scope，试试调整筛选" />
          </a-form>
        </div>

        <aside class="form-card page-panel apikey-side">
          <h3 class="section-title">怎么用</h3>
          <ol v-if="isAgentSa" class="usage-steps">
            <li>签发后<strong>立即复制</strong>明文 Key（只展示一次）。</li>
            <li>下载二进制，填绝对路径，复制 MCP JSON 到 <code>.cursor/mcp.json</code>。</li>
            <li>本页测通 → Reload → Tools & MCP 启用；Configure 见 Connected + Tools。</li>
            <li>开 Agent 对话，用自然语言问（如「当前空间有哪些流水线模板」）；不必记 Tool 名。</li>
          </ol>
          <ol v-else class="usage-steps">
            <li>创建后<strong>立即复制</strong>明文 Key（只展示一次）。</li>
            <li>写入 CI Secret / 本地环境变量，勿提交到 Git。</li>
            <li>请求头携带 Bearer，仅调用下方开放接口。</li>
            <li>对照 API Doc 查看参数、响应与试调说明。</li>
          </ol>

          <div v-if="apiDocUI" class="usage-block usage-doc">
            <div class="usage-label">API Doc</div>
            <p class="usage-doc-desc">
              默认 Scalar 阅读（OpenAPI 3）；需要试调时用 Swagger UI。点击开放接口可打开文档。
            </p>
            <div class="usage-doc-actions">
              <a-button type="primary" @click="openApiDoc()">Scalar 文档</a-button>
              <a-button @click="openApiDoc(apiDocTryIt)">Swagger 试调</a-button>
              <a-button v-if="apiDocOpenAPI" @click="openApiDoc(apiDocOpenAPI)">openapi.json</a-button>
              <a-button v-if="apiDocJSON" @click="openApiDoc(apiDocJSON)">swagger.json</a-button>
            </div>
            <code class="usage-doc-url">{{ apiDocUI }}</code>
          </div>

          <div class="usage-block">
            <div class="usage-label">鉴权头</div>
            <code>{{ options.usage?.auth_header || 'Authorization: Bearer <api_key>' }}</code>
          </div>

          <div class="usage-block">
            <div class="usage-label">调用示例</div>
            <pre class="usage-pre">{{ options.usage?.curl_example }}</pre>
          </div>

          <ul class="usage-notes">
            <li v-for="(n, i) in options.usage?.notes || []" :key="i">{{ n }}</li>
          </ul>

          <div class="usage-summary">
            <div class="usage-summary-label">本次将授予</div>
            <div v-if="selectedItems.length" class="usage-selected">
              <a-tag
                v-for="it in selectedItems"
                :key="it.code"
                size="small"
                color="arcoblue"
              >
                {{ it.display_name || it.code }}
              </a-tag>
            </div>
            <p v-else class="is-muted">尚未选择 scope</p>
            <div class="usage-meta">
              <div>有效期：{{ expireLabel }}</div>
              <div>开放接口覆盖：{{ selectedOpenCount }} / {{ form.scopes.length || 0 }}</div>
            </div>
          </div>
        </aside>
      </div>
      <a-empty v-else-if="!loading" description="无法加载可选 scopes" />
    </a-spin>

    <a-modal
      v-model:visible="confirmVisible"
      :title="
        isEdit
          ? '确认调整 Key 能力'
          : isRuntime
            ? '确认签发 Runtime Token'
            : isAgentSa
              ? '确认签发智能体 Key'
              : '确认创建 API Key'
      "
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="confirmVisible = false"
    >
      <a-descriptions :column="1" size="large" bordered>
        <a-descriptions-item v-if="!isRuntime" label="名称">{{ form.name }}</a-descriptions-item>
        <a-descriptions-item label="服务账号">{{ saName || '—' }}</a-descriptions-item>
        <a-descriptions-item v-if="!isEdit" :label="isRuntime ? 'TTL' : '有效期'">{{ expireLabel }}</a-descriptions-item>
        <a-descriptions-item v-if="isEdit" label="明文令牌">不变（无需更新 MCP）</a-descriptions-item>
        <a-descriptions-item v-if="!isEdit && !isRuntime && form.sync_to_secret" label="同步交付密钥">
          {{ previewSecretName }}（L3 空白名单）
        </a-descriptions-item>
        <a-descriptions-item v-if="!isEdit && !isRuntime && form.sync_to_ops_secret" label="同步运维密钥">
          {{ previewOpsSecretName }}（L3 空白名单）
        </a-descriptions-item>
        <a-descriptions-item v-if="!isEdit && !isRuntime && form.enable_encryption" label="应用层加密">
          启用{{ form.force_sealed_sensitive ? ' · 强制密封' : '' }}（创建后下载私钥）
        </a-descriptions-item>
        <a-descriptions-item label="Scopes">
          <div class="usage-selected">
            <a-tag
              v-for="it in selectedItems"
              :key="it.code"
              size="small"
            >
              {{ it.display_name || it.code }}
            </a-tag>
          </div>
        </a-descriptions-item>
      </a-descriptions>
      <a-alert
        v-if="hasWriteScopes"
        type="warning"
        show-icon
        class="apikey-alert"
        style="margin-top: 12px"
      >
        包含写操作 scopes，{{ isRuntime || isAgentSa ? '签发' : '创建' }}后即可调用变更类开放接口。
      </a-alert>
      <ModalSubmitFooter
        :ok-text="isEdit ? '确认保存' : isRuntime ? '确认签发' : isAgentSa ? '确认签发' : '确认创建'"
        :loading="submitting"
        block-reason=""
        @cancel="confirmVisible = false"
        @ok="() => (isEdit ? doUpdate() : doCreate())"
      />
    </a-modal>

    <a-modal
      v-model:visible="secretVisible"
      :title="isAgentSa ? 'Key 已签发 · 完成本机接入' : '请立即保存 API Key'"
      :footer="false"
      :mask-closable="false"
      :esc-to-close="false"
      :closable="false"
      unmount-on-close
      :width="isAgentSa ? 760 : 640"
      class="apikey-secret-modal"
    >
      <a-alert type="warning" show-icon class="apikey-alert">
        明文仅展示一次。关闭后无法再次查看，请先复制到本机配置或密钥库。
      </a-alert>
      <a-alert
        v-if="linkedSecretWarning"
        type="error"
        show-icon
        class="apikey-alert"
      >
        {{ linkedSecretWarning }}
      </a-alert>
      <div class="secret-box">
        <code>{{ createdSecret }}</code>
        <a-space>
          <a-button type="primary" @click="copySecret">复制 Key</a-button>
          <a-button @click="downloadSecret">下载 .txt</a-button>
        </a-space>
      </div>

      <template v-if="isAgentSa && createdSecret">
        <ol class="secret-next-steps">
          <li>复制 Key；下方 JSON 已带入 Key，确认 command 为<strong>绝对路径</strong>。</li>
          <li>配置放到 <code>.cursor/mcp.json</code>；本页可先「测连通」。</li>
          <li>Reload Window → Tools & MCP 启用；Configure：Local=<strong>Connected</strong> 且有 Tools。</li>
          <li>开 Agent 对话，用自然语言问空间数据（工作台第 4 步有可复制示例）。</li>
        </ol>
        <div class="probe-row">
          <a-button
            type="outline"
            size="small"
            :loading="probeLoading"
            @click="runCatalogProbe"
          >
            测连通（catalog）
          </a-button>
          <span v-if="probeResult" class="probe-result" :class="{ 'is-ok': probeResult.ok && !probeResult.namespace_mismatch, 'is-bad': !probeResult.ok }">
            {{ probeResultText }}
          </span>
        </div>
        <AgentClientSetupPanel
          :key="`mcp-${options?.service_account?.agent_client || 'cursor'}-${createdSecret.slice(0, 8)}`"
          :namespace="nsCode"
          :api-key="createdSecret"
          :default-client="options?.service_account?.agent_client || 'cursor'"
          compact
          :show-intro="false"
          :show-install="true"
        />
      </template>

      <div v-if="linkedSecretName" class="usage-block secret-usage">
        <div class="usage-label">已同步交付密钥</div>
        <code>{{ linkedSecretName }}</code>
        <a-space style="margin-top: 8px">
          <a-button type="outline" @click="goAuthorizeLinkedSecret">去授权给 Job</a-button>
          <a-button @click="goLinkedSecretDetail">查看密钥详情</a-button>
        </a-space>
      </div>
      <div v-if="linkedOpsSecretName" class="usage-block secret-usage">
        <div class="usage-label">已同步运维密钥</div>
        <code>{{ linkedOpsSecretName }}</code>
        <a-space style="margin-top: 8px">
          <a-button type="outline" @click="goAuthorizeLinkedOpsSecret">去授权（运维）</a-button>
          <a-button @click="goLinkedOpsSecretDetail">查看运维密钥</a-button>
        </a-space>
      </div>
      <div v-if="createdEncKid" class="usage-block secret-usage">
        <div class="usage-label">应用层加密已启用</div>
        <div>kid：<code>{{ createdEncKid }}</code></div>
        <div v-if="createdEncFingerprint" style="margin-top: 4px">
          指纹：<code>{{ createdEncFingerprint }}</code>
        </div>
        <a-space style="margin-top: 8px">
          <a-button type="outline" @click="downloadCreatedPrivate">重新下载私钥 PEM</a-button>
        </a-space>
        <p class="section-lead" style="margin-top: 8px">
          敏感读示例：<code>Accept-Sealed: jwe</code> +
          <code>POST /api/devops-server/v1/secret/{'{id}'}/resolve</code>
        </p>
      </div>

      <template v-if="!isAgentSa">
        <div class="usage-block secret-usage">
          <div class="usage-label">鉴权头</div>
          <code>Authorization: Bearer {{ createdSecret }}</code>
        </div>
        <div class="usage-block secret-usage">
          <div class="usage-label">快速验证</div>
          <pre class="usage-pre">{{ verifyCurl }}</pre>
          <a-space style="margin-top: 8px">
            <a-button @click="copyCurl">复制 curl</a-button>
            <a-button v-if="apiDocUI" @click="openApiDoc()">打开 API Doc</a-button>
          </a-space>
        </div>
      </template>

      <div class="usage-meta secret-meta">
        <div>有效期：{{ createdExpireLabel }}</div>
        <div>Scopes：{{ selectedItems.map((i) => i.display_name || i.code).join('、') }}</div>
      </div>
      <a-checkbox v-model="secretAck" class="secret-ack">
        <template v-if="isAgentSa">
          我已将 Key 写入本机 {{ agentClientLabel(options?.service_account?.agent_client) || '客户端' }}
          配置（或密钥库）{{ createdEncKid ? '，并保存加密私钥' : '' }}
        </template>
        <template v-else>
          我已将 Key{{ createdEncKid ? ' 与加密私钥' : '' }}保存到安全位置（CI Secret / 密钥库）
        </template>
      </a-checkbox>
      <div class="secret-footer">
        <a-tooltip v-if="!secretAck" content="请先勾选「我已保存」">
          <span class="disabled-btn-wrap">
            <a-button type="primary" :disabled="true">
              {{ isAgentSa ? '完成并回工作台' : '完成并返回列表' }}
            </a-button>
          </span>
        </a-tooltip>
        <a-button v-else type="primary" @click="finishAfterSecret">
          {{ isAgentSa ? '完成并回工作台' : '完成并返回列表' }}
        </a-button>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import AgentClientSetupPanel from '@/components/AgentClientSetupPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { hasPerm, permDenyReason } from '@/utils/perm'
import { downloadTextFile, generateMleKeyPair, MLE_ALG_RSA } from '@/utils/mleCrypto'
import { isAiAgentAccount, probeAssistantCatalog } from '@/utils/agentClientGuides'
import { agentClientLabel } from '@/utils/aiCatalog'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)
const keyId = computed(() => route.params.keyId)
const isEdit = computed(() => !!keyId.value && route.name === 'ServiceAccountApiKeyEdit')
const { goBack } = useFootprintBack({
  name: 'ServiceAccountApiKeyList',
  params: { id: route.params.id, saId: route.params.saId },
})

const loading = ref(false)
const submitting = ref(false)
const options = ref(null)
const form = ref({
  name: '',
  scopes: [],
  expire_days: 90,
  sync_to_secret: false,
  sync_ack: false,
  sync_to_ops_secret: false,
  sync_ops_ack: false,
  enable_encryption: false,
  enc_alg: MLE_ALG_RSA,
  enc_ack: false,
  force_sealed_sensitive: false,
})
const isRuntime = computed(() => !isEdit.value && String(route.query.runtime || '') === '1')
const scopeKeyword = ref('')
const onlyOpenAPI = ref(true)
const activePreset = ref('')
const confirmVisible = ref(false)
const linkedSecretId = ref('')
const linkedSecretName = ref('')
const linkedOpsSecretId = ref('')
const linkedOpsSecretName = ref('')
const linkedSecretWarning = ref('')
const secretVisible = ref(false)
const createdSecret = ref('')
const createdExpireLabel = ref('')
const secretAck = ref(false)
const createdEncKid = ref('')
const createdEncFingerprint = ref('')
const createdPrivatePem = ref('')
const probeLoading = ref(false)
const probeResult = ref(null)

const probeResultText = computed(() => {
  const r = probeResult.value
  if (!r) return ''
  if (!r.ok) return `失败：${r.error || r.status}`
  const ns = r.bound_namespace || '—'
  const cred = r.credential || {}
  const who = cred.subject_name || cred.name || ''
  if (r.namespace_mismatch && r.warning) {
    return `空间不一致：${r.warning}`
  }
  return who ? `Key 有效 · ${who} · 空间 ${ns}` : `Key 有效 · 空间 ${ns}`
})

const runCatalogProbe = async () => {
  if (!createdSecret.value) {
    Message.warning('无明文 Key')
    return
  }
  probeLoading.value = true
  probeResult.value = null
  try {
    const r = await probeAssistantCatalog(createdSecret.value, undefined, {
      expectedNamespace: nsCode.value,
    })
    probeResult.value = r
    if (r.ok) {
      if (r.namespace_mismatch) {
        Message.warning(r.warning || '空间不一致')
      } else {
        Message.success('Key 有效，请按弹窗步骤写入客户端配置')
      }
    } else {
      Message.error(r.error || '连通失败')
    }
  } finally {
    probeLoading.value = false
  }
}

const expireOptions = computed(() =>
  isAgentSa.value
    ? [
        { value: 30, label: '30 天', desc: '试用 / 排障' },
        { value: 90, label: '90 天', desc: '推荐' },
        { value: 180, label: '180 天', desc: '半年' },
        { value: 365, label: '365 天', desc: '长期上限' },
        { value: 0, label: '永不过期', desc: '需主动吊销' },
      ]
    : [
        { value: 30, label: '30 天', desc: '短期 CI' },
        { value: 90, label: '90 天', desc: '推荐轮换' },
        { value: 180, label: '180 天', desc: '半年集成' },
        { value: 365, label: '365 天', desc: '长期上限' },
        { value: 0, label: '永不过期', desc: '需主动吊销' },
      ],
)

const runtimeTtlSecond = ref(1800)
const runtimeTtlOptions = [
  { value: 1800, label: '30 分钟', desc: '默认' },
  { value: 3600, label: '60 分钟', desc: '上限' },
]

const WRITE_ACTIONS = new Set(['run', 'write', 'manage', 'execute', 'create', 'review'])

const saName = computed(
  () => options.value?.service_account?.display_name || options.value?.service_account?.user_name || '',
)
const nsCode = computed(() => options.value?.namespace || '')
const isAgentSa = computed(() => {
  if (isRuntime.value) return false
  if (['ai_reader', 'ai_agent'].includes(String(route.query.purpose || ''))) return true
  return isAiAgentAccount(options.value?.service_account)
})

const primaryActionLabel = computed(() => {
  if (isEdit.value) return '保存能力'
  if (isRuntime.value) return '签发'
  if (isAgentSa.value) return '签发 Key'
  return '创建'
})

const apiDocUI = computed(() => options.value?.usage?.api_doc_ui || '/api/devops-server/v1/apidoc/ui.html')
const apiDocJSON = computed(
  () => options.value?.usage?.api_doc_json || '/api/devops-server/v1/apidoc/swagger.json',
)
const apiDocOpenAPI = computed(
  () => options.value?.usage?.api_doc_openapi || '/api/devops-server/v1/apidoc/openapi.json',
)
const apiDocTryIt = computed(
  () =>
    options.value?.usage?.api_doc_try_it ||
    (apiDocUI.value.endsWith('/ui.html')
      ? apiDocUI.value.replace(/\/ui\.html$/, '/swagger.html')
      : '/api/devops-server/v1/apidoc/swagger.html'),
)

const endpointDocURL = (ep) => {
  if (ep?.doc_url) return ep.doc_url
  // 与 Scalar 约定：#tag/{tag}/{operationId}（中文 tag 保持字面量）
  if (ep?.tag && ep?.function_name) {
    const tag = String(ep.tag).replace(/ /g, '-')
    return `${apiDocUI.value}#tag/${tag}/${ep.function_name}`
  }
  return apiDocUI.value
}

const openApiDoc = (url) => {
  const target = url || apiDocUI.value
  if (!target) return
  window.open(target, '_blank', 'noopener,noreferrer')
}

const scopeItems = computed(() => options.value?.items || [])

const filteredGroups = computed(() => {
  const kw = scopeKeyword.value.trim().toLowerCase()
  const map = new Map()
  for (const item of scopeItems.value) {
    if (onlyOpenAPI.value && !item.has_open_api) continue
    if (kw) {
      const hay = `${item.display_name || ''} ${item.code} ${item.description || ''}`.toLowerCase()
      if (!hay.includes(kw)) continue
    }
    const domain = item.domain || 'other'
    if (!map.has(domain)) {
      map.set(domain, {
        domain,
        label: item.domain_label || domain,
        items: [],
      })
    }
    map.get(domain).items.push(item)
  }
  return [...map.values()]
})

const selectedItems = computed(() => {
  const set = new Set(form.value.scopes)
  return scopeItems.value.filter((it) => set.has(it.code))
})

const hasWriteScopes = computed(() =>
  selectedItems.value.some(
    (it) => WRITE_ACTIONS.has(it.action) || it.access_mode === 'write',
  ),
)

const selectedOpenCount = computed(
  () => selectedItems.value.filter((it) => it.has_open_api).length,
)

const expireLabel = computed(() => {
  if (isRuntime.value) {
    const hit = runtimeTtlOptions.find((o) => o.value === runtimeTtlSecond.value)
    return hit ? `${hit.label}（${hit.desc}）` : `${runtimeTtlSecond.value}s`
  }
  const hit = expireOptions.value.find((o) => o.value === form.value.expire_days)
  return hit ? `${hit.label}（${hit.desc}）` : '—'
})

const syncDenyReason = computed(() => {
  if (isRuntime.value) return ''
  if (hasPerm('flow.secret:manage')) return ''
  return (
    permDenyReason('flow.secret:manage') ||
    '同步为密钥需要 flow.secret:manage，请先申请该能力或关闭同步开关'
  )
})

const onSyncToggle = (on) => {
  if (on && syncDenyReason.value) {
    form.value.sync_to_secret = false
    form.value.sync_ack = false
    Message.warning(syncDenyReason.value)
    return
  }
  if (!on) form.value.sync_ack = false
}

const onSyncOpsToggle = (on) => {
  if (on && syncDenyReason.value) {
    form.value.sync_to_ops_secret = false
    form.value.sync_ops_ack = false
    Message.warning(syncDenyReason.value)
    return
  }
  if (!on) form.value.sync_ops_ack = false
}

const submitBlockReason = computed(() => {
  if (!isRuntime.value && !form.value.name?.trim()) return '请填写 Key 名称'
  if (!form.value.scopes?.length) return '请至少选择一个 scope'
  if (isEdit.value) return ''
  if (!isRuntime.value && (form.value.expire_days === null || form.value.expire_days === undefined)) {
    return '请选择有效期'
  }
  if (
    !isRuntime.value &&
    (form.value.sync_to_secret || form.value.sync_to_ops_secret) &&
    syncDenyReason.value
  ) {
    return syncDenyReason.value
  }
  if (!isRuntime.value && form.value.sync_to_secret && !form.value.sync_ack) {
    return '开启交付同步时请勾选风险确认'
  }
  if (!isRuntime.value && form.value.sync_to_ops_secret && !form.value.sync_ops_ack) {
    return '开启运维同步时请勾选风险确认'
  }
  if (!isRuntime.value && form.value.enable_encryption && !form.value.enc_ack) {
    return '启用应用层加密须勾选私钥离线保管确认'
  }
  if (!isRuntime.value && form.value.enable_encryption && !window.crypto?.subtle) {
    return '当前浏览器不支持 WebCrypto，请关闭加密或换用现代浏览器后在详情页配置'
  }
  return ''
})

const onEncToggle = (on) => {
  if (!on) {
    form.value.enc_ack = false
    form.value.force_sealed_sensitive = false
    form.value.enc_alg = MLE_ALG_RSA
  }
}

const sanitizeSecretPart = (s) => {
  const raw = String(s || '')
    .toLowerCase()
    .trim()
  let out = ''
  let prev = false
  for (const ch of raw) {
    if (/[a-z0-9]/.test(ch)) {
      out += ch
      prev = false
    } else if (ch === '_' || ch === '-' || ch === '.' || ch === ' ') {
      if (!prev && out) {
        out += '_'
        prev = true
      }
    }
  }
  out = out.replace(/^_+|_+$/g, '')
  return out || 'x'
}

const previewSecretName = computed(() => {
  const sa = sanitizeSecretPart(saName.value || 'sa').replace(/^sa_/, '')
  const key = sanitizeSecretPart(form.value.name || 'key')
  return `sa_${sa}_key_${key}`
})

const previewOpsSecretName = computed(() => `${previewSecretName.value}_ops`)

const verifyCurl = computed(() => {
  const token = createdSecret.value || '<api_key>'
  const sample = options.value?.usage?.curl_example || ''
  return sample.replaceAll('<api_key>', token)
})

const toggleScope = (code) => {
  const set = new Set(form.value.scopes || [])
  if (set.has(code)) set.delete(code)
  else set.add(code)
  form.value.scopes = [...set]
  activePreset.value = ''
}

const applyPreset = (preset) => {
  form.value.scopes = [...(preset.scopes || [])]
  activePreset.value = preset.key
}

const selectAllVisible = () => {
  const set = new Set(form.value.scopes || [])
  for (const g of filteredGroups.value) {
    for (const it of g.items) set.add(it.code)
  }
  form.value.scopes = [...set]
  activePreset.value = ''
}

const clearScopes = () => {
  form.value.scopes = []
  activePreset.value = ''
}

const applyAgentDefaults = () => {
  if (isRuntime.value || !isAgentSa.value) return
  // 名称：按目标客户端预填，用户可改
  if (!form.value.name?.trim()) {
    const client = String(options.value?.service_account?.agent_client || '').trim() || 'agent'
    const safe = client.replace(/[^a-zA-Z0-9_-]+/g, '-').replace(/^-+|-+$/g, '') || 'agent'
    form.value.name = `${safe}-mcp`
  }
  // 智能体默认不开同步密钥 / MLE（MCP 本机持 Key）
  form.value.sync_to_secret = false
  form.value.sync_ack = false
  form.value.sync_to_ops_secret = false
  form.value.sync_ops_ack = false
  form.value.enable_encryption = false
  form.value.enc_ack = false
  form.value.force_sealed_sensitive = false
  // 有效期保持 90 天（已是表单初始值）；高危由后端强制
  if (form.value.expire_days === null || form.value.expire_days === undefined) {
    form.value.expire_days = 90
  }
}

const loadOptions = async () => {
  try {
    loading.value = true
    options.value = await API.mcenter.ServiceAccountAPIKeyScopeOptions(nsId.value, saId.value)
    const items = options.value?.items || []
    onlyOpenAPI.value = items.some((i) => i.has_open_api)

    if (isEdit.value) {
      const detail = await API.mcenter.ServiceAccountAPIKeyDetail(
        nsId.value,
        saId.value,
        keyId.value,
      )
      if (detail?.locked) {
        Message.error('Key 已吊销，无法调整能力')
        goBack()
        return
      }
      if (detail?.expired) {
        Message.error('Key 已过期，无法调整能力')
        goBack()
        return
      }
      form.value.name = detail?.name || ''
      form.value.scopes = [...(detail?.scopes || [])]
      activePreset.value = ''
      return
    }

    applyAgentDefaults()
    const presets = options.value?.presets || []
    // 智能体优先「开放只读」；若无则全选有开放接口的只读项
    const openRead = presets.find((p) => p.key === 'all_open_read')
    if (openRead?.scopes?.length) {
      applyPreset(openRead)
    } else if (isAgentSa.value && !form.value.scopes?.length) {
      const readCodes = items
        .filter((i) => i.has_open_api && !isWriteScopeCode(i.code))
        .map((i) => i.code)
      if (readCodes.length) {
        form.value.scopes = readCodes
        activePreset.value = ''
      }
    }
  } catch {
    options.value = null
    if (isEdit.value) Message.error('加载 Key 失败')
  } finally {
    loading.value = false
  }
}

const isWriteScopeCode = (code) => {
  const parts = String(code || '').toLowerCase().split(/[:.]/)
  const action = parts[parts.length - 1] || ''
  return WRITE_ACTIONS.has(action)
}

const openConfirm = () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  confirmVisible.value = true
}

const doUpdate = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  try {
    submitting.value = true
    await API.mcenter.UpdateServiceAccountAPIKey(nsId.value, saId.value, keyId.value, {
      name: form.value.name.trim(),
      scopes: form.value.scopes,
    })
    confirmVisible.value = false
    Message.success('能力已更新；明文不变，可直接继续用现有 MCP Key')
    router.replace({
      name: 'ServiceAccountApiKeyDetail',
      params: { id: nsId.value, saId: saId.value, keyId: keyId.value },
    })
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const doCreate = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  try {
    submitting.value = true
    createdEncKid.value = ''
    createdEncFingerprint.value = ''
    createdPrivatePem.value = ''
    let resp
    if (isRuntime.value) {
      resp = await API.mcenter.IssueServiceAccountRuntimeToken(nsId.value, saId.value, {
        scopes: form.value.scopes,
        ttl_second: runtimeTtlSecond.value,
      })
      createdExpireLabel.value = expireLabel.value
    } else {
      const days = Number(form.value.expire_days) || 0
      resp = await API.mcenter.CreateServiceAccountAPIKey(nsId.value, saId.value, {
        name: form.value.name.trim(),
        scopes: form.value.scopes,
        expire_ttl_second: days > 0 ? days * 24 * 3600 : 0,
        sync_to_secret: !!form.value.sync_to_secret,
        sync_ack: !!form.value.sync_ack,
        sync_to_ops_secret: !!form.value.sync_to_ops_secret,
        sync_ops_ack: !!form.value.sync_ops_ack,
      })
      createdExpireLabel.value = expireLabel.value

      if (form.value.enable_encryption && resp?.id) {
        try {
          const pair = await generateMleKeyPair(form.value.enc_alg || MLE_ALG_RSA)
          createdPrivatePem.value = pair.privatePem
          downloadTextFile(`api-key-${resp.id}-private.pem`, pair.privatePem)
          const encView = await API.mcenter.PutServiceAccountAPIKeyEncryption(
            nsId.value,
            saId.value,
            resp.id,
            {
              public_jwk: pair.publicJwkJson,
              force_sealed_sensitive: !!form.value.force_sealed_sensitive,
              ack_private_key_offline: true,
            },
          )
          createdEncKid.value = encView?.kid || ''
          createdEncFingerprint.value = encView?.fingerprint || ''
        } catch (e) {
          Message.warning(
            `API Key 已创建，但应用层加密注册失败：${e?.message || '未知错误'}。可在详情页重试。`,
          )
        }
      }
    }
    createdSecret.value = resp?.access_token || ''
    probeResult.value = null
    linkedSecretId.value = resp?.linked_secret_id || ''
    linkedSecretName.value = resp?.linked_secret_name || ''
    linkedOpsSecretId.value = resp?.linked_ops_secret_id || ''
    linkedOpsSecretName.value = resp?.linked_ops_secret_name || ''
    linkedSecretWarning.value = resp?.linked_secret_warning || ''
    secretAck.value = false
    confirmVisible.value = false
    secretVisible.value = true
    if (linkedSecretWarning.value) {
      Message.warning(linkedSecretWarning.value)
    } else {
      Message.success(isRuntime.value ? 'Runtime Token 已签发，请立即保存' : '创建成功，请立即保存明文')
    }
  } finally {
    submitting.value = false
  }
}

const downloadCreatedPrivate = () => {
  if (!createdPrivatePem.value) {
    Message.warning('当前会话已无私钥缓存，请到详情页重新生成')
    return
  }
  downloadTextFile(
    `api-key-${createdEncKid.value || 'enc'}-private.pem`,
    createdPrivatePem.value,
  )
  Message.success('私钥已再次下载')
}

const goAuthorizeLinkedSecret = () => {
  if (!linkedSecretId.value) return
  router.push({
    name: 'SecretAccessEdit',
    params: { id: linkedSecretId.value },
  })
}

const goLinkedSecretDetail = () => {
  if (!linkedSecretId.value) return
  router.push({
    name: 'SecretDetail',
    params: { id: linkedSecretId.value },
  })
}

const goAuthorizeLinkedOpsSecret = () => {
  if (!linkedOpsSecretId.value) return
  router.push({
    name: 'OpsSecretAccessEdit',
    params: { id: linkedOpsSecretId.value },
  })
}

const goLinkedOpsSecretDetail = () => {
  if (!linkedOpsSecretId.value) return
  router.push({
    name: 'OpsSecretDetail',
    params: { id: linkedOpsSecretId.value },
  })
}

const copySecret = async () => {
  try {
    await navigator.clipboard.writeText(createdSecret.value)
    Message.success('已复制到剪贴板')
  } catch {
    Message.error('复制失败，请手动选中复制')
  }
}

const copyCurl = async () => {
  try {
    await navigator.clipboard.writeText(verifyCurl.value)
    Message.success('已复制 curl')
  } catch {
    Message.error('复制失败')
  }
}

const downloadSecret = () => {
  const name = (form.value.name || 'api-key').replace(/[^\w.-]+/g, '_')
  const body = [
    `# DevOps API Key`,
    `# name: ${form.value.name}`,
    `# sa: ${saName.value}`,
    `# expire: ${createdExpireLabel.value}`,
    `# scopes: ${form.value.scopes.join(', ')}`,
    ``,
    createdSecret.value,
    ``,
  ].join('\n')
  const blob = new Blob([body], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${name}.txt`
  a.click()
  URL.revokeObjectURL(url)
  Message.success('已开始下载')
}

const finishAfterSecret = () => {
  if (!secretAck.value) {
    Message.warning('请先确认已保存 Key')
    return
  }
  secretVisible.value = false
  goBack()
}

onMounted(loadOptions)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.disabled-btn-wrap {
  display: inline-block;
}

.apikey-form-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 320px;
  gap: 16px;
  align-items: start;
}

.apikey-alert {
  margin-bottom: 16px;
}

.section-title {
  margin: 0 0 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.section-lead {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.apikey-form .section-title {
  margin-top: 20px;
}

.apikey-form .section-title:first-of-type {
  margin-top: 0;
}

.expire-cards {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
}

.expire-card {
  text-align: left;
  padding: 12px 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  min-width: 0;
}

.expire-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.expire-card-title {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  white-space: nowrap;
}

.expire-card-desc {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.35;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.usage-meta {
  margin-top: 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.6;
}

.secret-ack {
  display: block;
  margin: 14px 0 12px;
}

.secret-footer {
  display: flex;
  justify-content: flex-end;
}

.secret-meta {
  margin-top: 8px;
  word-break: break-word;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
  margin-bottom: 8px;
}

.preset-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 110px;
}

.preset-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.preset-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.preset-desc {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
  flex: 1;
}

.preset-meta {
  font-size: 11px;
  color: rgb(var(--primary-6));
}

.scope-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12px;
  margin-top: 8px;
}

.scope-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.scope-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.submit-block-hint {
  margin: 0 0 12px;
  font-size: 12px;
  color: rgb(var(--warning-6));
}

.scope-groups {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.scope-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--color-border-1);
}

.scope-group-head h4 {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.scope-group-head span {
  font-size: 12px;
  color: var(--color-text-3);
}

.scope-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.scope-row {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.scope-row.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.scope-row.is-closed {
  opacity: 0.78;
}

.scope-row-body {
  flex: 1;
  min-width: 0;
}

.scope-row-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.scope-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.scope-code {
  display: inline-block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.scope-desc {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.5;
}

.scope-eps {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px dashed var(--color-border-2);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.scope-ep {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr) auto;
  gap: 4px 8px;
  align-items: baseline;
  font-size: 12px;
  padding: 6px 8px;
  border: 1px solid transparent;
  text-decoration: none;
  color: inherit;
}

.scope-ep.is-link {
  cursor: pointer;
}

.scope-ep.is-link:hover {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.scope-ep-method {
  font-weight: 600;
  color: rgb(var(--primary-6));
}

.scope-ep-path {
  color: var(--color-text-1);
  word-break: break-all;
}

.scope-ep-desc {
  grid-column: 2;
  color: var(--color-text-3);
}

.scope-ep-doc {
  grid-column: 3;
  grid-row: 1 / span 2;
  align-self: center;
  color: rgb(var(--primary-6));
  white-space: nowrap;
}

.scope-ep-more {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.scope-ep-more a {
  color: rgb(var(--primary-6));
}

.usage-doc-desc {
  margin: 0 0 10px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.usage-doc-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}

.usage-doc-url {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  word-break: break-all;
}

.apikey-side {
  position: sticky;
  top: 16px;
}

.usage-steps {
  margin: 0 0 16px;
  padding-left: 18px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.6;
}

.usage-block {
  margin-bottom: 14px;
}

.usage-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.usage-block code,
.usage-pre {
  display: block;
  padding: 10px 12px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  font-size: 12px;
  line-height: 1.5;
  word-break: break-all;
  white-space: pre-wrap;
  color: var(--color-text-1);
}

.usage-notes {
  margin: 0 0 16px;
  padding-left: 18px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.55;
}

.usage-summary-label {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.usage-selected {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.is-muted {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.secret-box {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 12px 0;
  padding: 12px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  word-break: break-all;
}

.secret-box code {
  flex: 1;
  font-size: 13px;
}

.secret-usage {
  margin-top: 8px;
}

.probe-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 12px 0 10px;
}

.probe-result {
  font-size: 12px;
  color: var(--color-text-3);
}

.probe-result.is-ok {
  color: rgb(var(--success-6));
}

.probe-result.is-bad {
  color: rgb(var(--danger-6));
}

.secret-next-steps {
  margin: 12px 0 0;
  padding: 12px 12px 12px 28px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.secret-next-steps li + li {
  margin-top: 6px;
}

.secret-next-steps code {
  font-size: 11px;
  padding: 0 4px;
  background: var(--color-fill-2);
}

@media (max-width: 1100px) {
  .apikey-form-layout {
    grid-template-columns: 1fr;
  }

  .apikey-side {
    position: static;
  }
}

@media (max-width: 900px) {
  .expire-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .expire-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
