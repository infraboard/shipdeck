<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.name }}</h1>
              <a-badge :status="statusOf(detail).status" :text="statusOf(detail).text" />
              <a-tag v-if="saName" color="purple" size="medium">{{ saName }}</a-tag>
            </div>
            <p class="detail-hero-desc">
              机器凭证详情：库内仅存哈希；用量热路径写 Redis，定时刷库。临时调用请用 Runtime Token。
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-tooltip
              :content="
                detail.locked || detail.expired
                  ? '已失效，无法轮换'
                  : linkedRotateTip
              "
            >
              <span>
                <a-button
                  type="primary"
                  :disabled="detail.locked || detail.expired"
                  :loading="rotating"
                  @click="rotateKey"
                >
                  <template #icon><icon-refresh /></template>
                  轮换
                </a-button>
              </span>
            </a-tooltip>
            <a-tooltip
              :content="detail.locked ? '已吊销' : linkedRevokeTip"
            >
              <span>
                <a-button
                  status="danger"
                  :disabled="detail.locked"
                  :loading="revoking"
                  @click="revokeKey"
                >
                  <template #icon><icon-delete /></template>
                  吊销
                </a-button>
              </span>
            </a-tooltip>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="概览">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">令牌</div>
                          <div class="detail-field-value">
                            <code>{{ detail.access_token_masked }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.issue_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">过期时间</div>
                          <div class="detail-field-value">
                            {{ detail.expired_at ? formatTime(detail.expired_at) : '永不过期' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近使用</div>
                          <div class="detail-field-value">
                            {{ detail.last_used_at ? formatTime(detail.last_used_at) : '尚无记录' }}
                            <a-tag
                              v-if="detail.usage_status === 'never_used'"
                              size="small"
                              color="orangered"
                              style="margin-left: 8px"
                            >
                              从未使用
                            </a-tag>
                            <a-tag
                              v-else-if="detail.usage_status === 'stale'"
                              size="small"
                              color="gold"
                              style="margin-left: 8px"
                            >
                              闲置
                            </a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">首次使用</div>
                          <div class="detail-field-value">
                            {{ detail.first_used_at ? formatTime(detail.first_used_at) : '尚无' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">联动交付密钥</div>
                          <div class="detail-field-value">
                            <a-link
                              v-if="detail.linked_secret_id"
                              @click="goLinkedSecret"
                            >
                              {{ detail.linked_secret_name || detail.linked_secret_id }}
                            </a-link>
                            <span v-else class="is-muted">未同步</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">联动运维密钥</div>
                          <div class="detail-field-value">
                            <a-link
                              v-if="detail.linked_ops_secret_id"
                              @click="goLinkedOpsSecret"
                            >
                              {{ detail.linked_ops_secret_name || detail.linked_ops_secret_id }}
                            </a-link>
                            <span v-else class="is-muted">未同步</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">Scopes</div>
                          <div class="detail-field-value">
                            <div v-if="detail.scopes?.length" class="scope-tags">
                              <a-tag
                                v-for="s in detail.scopes"
                                :key="s"
                                size="small"
                              >
                                {{ permLabel(s) }}
                              </a-tag>
                            </div>
                            <span v-else class="is-muted">—</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <div class="coverage-head">
                        <div class="coverage-head-main">
                          <h3 class="detail-block-title">应用层加密（MLE）</h3>
                          <a-tag
                            v-if="encView?.enabled"
                            size="small"
                            color="green"
                          >
                            已启用
                          </a-tag>
                          <a-tag v-else size="small">未配置</a-tag>
                        </div>
                        <a-button
                          size="small"
                          type="text"
                          class="mle-doc-link"
                          @click="openMleGuide"
                        >
                          使用指南
                        </a-button>
                      </div>
                      <p class="coverage-hint">
                        <strong>响应加密</strong>：服务端仅保存客户端公钥；敏感 OpenAPI（如
                        <code>POST /secret/{'{id}'}/resolve</code>
                        + <code>Accept-Sealed: jwe</code>）下发 JWE。私钥只在本地保存。
                        <strong>请求加密</strong>（正交）：
                        <code>GET /secret/platform_encryption</code>
                        取平台公钥，创建/更新时传
                        <code>secret_value_sealed</code>。TLS 仍为必选底座，不能替代 mTLS 客户端认证。
                        多语言（Go / Python / Node / Java / cURL）见
                        <a href="/docs/api-key-mle.html" target="_blank" rel="noopener noreferrer"
                          >使用指南</a
                        >。
                      </p>

                      <div v-if="encView?.enabled" class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">kid</div>
                          <div class="detail-field-value">
                            <code>{{ encView.kid || '—' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">算法</div>
                          <div class="detail-field-value">
                            {{ encView.alg || '—' }} / {{ encView.enc || '—' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">公钥指纹</div>
                          <div class="detail-field-value">
                            <code>{{ encView.fingerprint || '—' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">强制密封</div>
                          <div class="detail-field-value">
                            {{ encView.forced_seal ? '是' : '否' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">注册时间</div>
                          <div class="detail-field-value">
                            {{ encView.registered_at ? formatTime(encView.registered_at) : '—' }}
                          </div>
                        </div>
                      </div>

                      <a-alert
                        v-if="pendingPrivatePem"
                        type="warning"
                        show-icon
                        style="margin: 12px 0"
                      >
                        私钥已在浏览器生成，请立即下载并离线保管。关闭页面前服务端不会再提供该私钥。
                        <div style="margin-top: 8px">
                          <a-button size="small" type="primary" @click="downloadPendingPrivate">
                            下载私钥 PEM
                          </a-button>
                        </div>
                      </a-alert>

                      <div class="mle-actions">
                        <a-form-item label="密钥算法" style="margin-bottom: 8px">
                          <a-radio-group
                            v-model="encKeyAlg"
                            type="button"
                            size="small"
                            :disabled="!!detail.locked"
                          >
                            <a-radio value="RSA-OAEP-256">RSA-OAEP-256（默认）</a-radio>
                            <a-radio value="ECDH-ES+A256KW">ECDH-ES P-256</a-radio>
                          </a-radio-group>
                        </a-form-item>
                        <a-checkbox v-model="encForceSealed" :disabled="!!detail.locked">
                          强制密封敏感读（force_sealed）
                        </a-checkbox>
                        <a-checkbox v-model="encAckOffline" :disabled="!!detail.locked">
                          确认私钥仅客户端保存，服务端不托管
                        </a-checkbox>
                        <div class="mle-btns">
                          <a-tooltip :content="encEnableBlockReason" :disabled="!encEnableBlockReason">
                            <span>
                              <a-button
                                type="primary"
                                size="small"
                                :disabled="!!encEnableBlockReason"
                                :loading="encSaving"
                                @click="enableEncryption"
                              >
                                {{ encView?.enabled ? '轮换公钥' : '生成并启用' }}
                              </a-button>
                            </span>
                          </a-tooltip>
                          <a-tooltip
                            :content="encTestBlockReason"
                            :disabled="!encTestBlockReason"
                          >
                            <span>
                              <a-button
                                size="small"
                                :disabled="!!encTestBlockReason"
                                :loading="encTesting"
                                @click="testEncryption"
                              >
                                联调密封
                              </a-button>
                            </span>
                          </a-tooltip>
                          <a-tooltip
                            :content="encDisableBlockReason"
                            :disabled="!encDisableBlockReason"
                          >
                            <span>
                              <a-button
                                size="small"
                                status="danger"
                                :disabled="!!encDisableBlockReason"
                                :loading="encDeleting"
                                @click="disableEncryption"
                              >
                                关闭加密
                              </a-button>
                            </span>
                          </a-tooltip>
                        </div>
                      </div>

                      <div v-if="encTestResult" class="mle-test-result">
                        <div class="detail-field-label">联调结果（请用私钥解密 JWE，应等于 plaintext）</div>
                        <pre class="mle-pre">{{ encTestResultText }}</pre>
                      </div>
                    </section>

                    <section class="detail-block">
                      <div class="coverage-head">
                        <h3 class="detail-block-title">可调用的开放接口</h3>
                        <a-button
                          v-if="apiDocUI"
                          size="small"
                          type="text"
                          @click="openApiDoc()"
                        >
                          API Doc
                        </a-button>
                      </div>
                      <p class="coverage-hint">
                        由本 Key 的 scopes 与平台 OpenAPI 标注求交；无开放接口的 scope 无法用 Bearer 调通。
                      </p>
                      <a-spin :loading="scopeLoading">
                        <div v-if="coveredScopes.length" class="coverage-list">
                          <div
                            v-for="item in coveredScopes"
                            :key="item.code"
                            class="coverage-row"
                            :class="{ 'is-closed': !item.has_open_api }"
                          >
                            <div class="coverage-row-title">
                              <span>{{ item.display_name || item.code }}</span>
                              <a-tag
                                v-if="item.has_open_api"
                                size="small"
                                color="green"
                              >
                                {{ item.open_endpoint_count }} 个开放接口
                              </a-tag>
                              <a-tag v-else size="small">无开放接口</a-tag>
                            </div>
                            <code class="coverage-code">{{ item.code }}</code>
                            <div v-if="item.open_endpoints?.length" class="scope-eps">
                              <a
                                v-for="(ep, idx) in item.open_endpoints"
                                :key="`${ep.method}-${ep.path}-${idx}`"
                                class="scope-ep"
                                :class="{ 'is-link': !!endpointDocURL(ep) }"
                                :href="endpointDocURL(ep) || undefined"
                                :target="endpointDocURL(ep) ? '_blank' : undefined"
                                :rel="endpointDocURL(ep) ? 'noopener noreferrer' : undefined"
                              >
                                <span class="scope-ep-method">{{ ep.method }}</span>
                                <code class="scope-ep-path">{{ ep.path }}</code>
                                <span v-if="ep.description" class="scope-ep-desc">{{
                                  ep.description
                                }}</span>
                              </a>
                              <p
                                v-if="item.open_endpoint_count > item.open_endpoints.length"
                                class="scope-ep-more"
                              >
                                另有
                                {{ item.open_endpoint_count - item.open_endpoints.length }}
                                个接口，见 API Doc
                              </p>
                            </div>
                          </div>
                        </div>
                        <a-empty
                          v-else-if="!scopeLoading"
                          description="未勾选 scopes，或 scopes 均无开放接口"
                        />
                      </a-spin>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="usage" title="使用统计">
                <div class="detail-tab-panel">
                  <a-alert
                    v-if="usageHygieneAlert"
                    :type="usageHygieneAlert.type"
                    show-icon
                    style="margin-bottom: 12px"
                  >
                    {{ usageHygieneAlert.text }}
                  </a-alert>
                  <DetailTabOverviewShell
                    title="用量摘要"
                    :subtitle="usageSubtitle"
                  >
                    <template #actions>
                      <a-button size="small" :loading="usageLoading" @click="loadUsage">
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="总请求"
                        :value="usage?.request_count ?? 0"
                        highlight
                      />
                      <DetailTabMetricChip
                        label="成功"
                        :value="usage?.success_count ?? 0"
                      />
                      <DetailTabMetricChip
                        label="错误"
                        :value="usage?.error_count ?? 0"
                      />
                      <DetailTabMetricChip
                        label="拒绝"
                        :value="usage?.deny_count ?? 0"
                      />
                    </template>
                  </DetailTabOverviewShell>

                  <a-spin :loading="usageLoading">
                    <div class="usage-last card-block">
                      <h3 class="detail-block-title">最近一次调用</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">首次使用</div>
                          <div class="detail-field-value">
                            {{
                              usage?.first_used_at
                                ? formatTime(usage.first_used_at)
                                : '尚无'
                            }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">时间</div>
                          <div class="detail-field-value">
                            {{ usage?.last_used_at ? formatTime(usage.last_used_at) : '—' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">IP</div>
                          <div class="detail-field-value">
                            <code>{{ usage?.last_used_ip || '—' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">方法</div>
                          <div class="detail-field-value">
                            {{ usage?.last_used_method || '—' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">路径</div>
                          <div class="detail-field-value">
                            <code>{{ usage?.last_used_path || '—' }}</code>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">User-Agent</div>
                          <div class="detail-field-value is-muted">
                            {{ usage?.last_user_agent || '—' }}
                          </div>
                        </div>
                      </div>
                    </div>

                    <h3 class="detail-block-title" style="margin-top: 20px">近 20 条摘要</h3>
                    <a-table
                      :data="recentRows"
                      :pagination="false"
                      row-key="_rk"
                      :bordered="false"
                    >
                      <template #columns>
                        <a-table-column title="时间" :width="180">
                          <template #cell="{ record }">
                            {{ formatTime(record.time) }}
                          </template>
                        </a-table-column>
                        <a-table-column title="IP" data-index="ip" :width="140" />
                        <a-table-column title="方法" data-index="method" :width="80" />
                        <a-table-column title="路径" data-index="path" />
                        <a-table-column title="状态" :width="100">
                          <template #cell="{ record }">
                            <a-tag
                              v-if="record.denied"
                              size="small"
                              color="orangered"
                            >
                              拒绝 {{ record.status || 403 }}
                            </a-tag>
                            <a-tag
                              v-else-if="record.status >= 400"
                              size="small"
                              color="red"
                            >
                              {{ record.status }}
                            </a-tag>
                            <span v-else>{{ record.status || '—' }}</span>
                          </template>
                        </a-table-column>
                      </template>
                      <template #empty>
                        <a-empty description="尚无调用记录（被 OpenAPI 使用后才会出现）" />
                      </template>
                    </a-table>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <a-alert type="info" show-icon style="margin-bottom: 12px">
                    记录创建 / 轮换 / 吊销及同步交付/运维密钥事件；轮换与吊销请使用页头操作。
                  </a-alert>
                  <OperationLogPanel
                    :token-id="String(keyId || '')"
                    :show-overview-header="true"
                    :show-toolbar="false"
                    overview-subtitle="本 Key 的创建 / 轮换 / 吊销及同步 Secret 事件（按 token_id 过滤）"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="API Key 不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconRefresh, IconDelete } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { ensurePermissionCatalog, permLabel } from '@/utils/perm'
import { downloadTextFile, generateMleKeyPair, MLE_ALG_RSA } from '@/utils/mleCrypto'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)
const keyId = computed(() => route.params.keyId)

const { goBack } = useFootprintBack({
  name: 'ServiceAccountApiKeyList',
  params: { id: route.params.id, saId: route.params.saId },
})
const { activeTab } = useTabAnchor(['basic', 'usage', 'events'], {
  defaultTab: 'basic',
  legacyTabMap: { actions: 'events' },
})

const loading = ref(false)
const usageLoading = ref(false)
const scopeLoading = ref(false)
const rotating = ref(false)
const revoking = ref(false)
const detail = ref(null)
const usage = ref(null)
const scopeOptions = ref(null)
const saName = ref('')
let usagePollTimer = null

const encSaving = ref(false)
const encTesting = ref(false)
const encDeleting = ref(false)
const encAckOffline = ref(false)
const encForceSealed = ref(false)
const encKeyAlg = ref(MLE_ALG_RSA)
const pendingPrivatePem = ref('')
const encTestResult = ref(null)

const encView = computed(() => detail.value?.encryption || null)

const encEnableBlockReason = computed(() => {
  if (detail.value?.locked) return 'Key 已吊销，无法配置加密'
  if (detail.value?.expired) return 'Key 已过期，无法配置加密'
  if (!encAckOffline.value) return '请勾选确认：私钥仅客户端保存'
  if (!window.crypto?.subtle) return '当前浏览器不支持 WebCrypto，请换用现代浏览器或 CLI 上传公钥'
  return ''
})

const encTestBlockReason = computed(() => {
  if (!encView.value?.enabled) return '请先启用应用层加密'
  if (detail.value?.locked) return 'Key 已吊销'
  return ''
})

const encDisableBlockReason = computed(() => {
  if (!encView.value?.enabled) return '尚未启用加密'
  if (detail.value?.locked) return 'Key 已吊销'
  return ''
})

const encTestResultText = computed(() => {
  if (!encTestResult.value) return ''
  return JSON.stringify(encTestResult.value, null, 2)
})

const apiDocUI = computed(
  () => scopeOptions.value?.usage?.api_doc_ui || '/api/devops-server/v1/apidoc/ui.html',
)

const recentRows = computed(() =>
  (usage.value?.recent || []).map((r, i) => ({
    ...r,
    _rk: `${r.time || ''}-${r.ip || ''}-${r.method || ''}-${r.path || ''}-${r.status || 0}-${i}`,
  })),
)

const usageSubtitle = computed(() => {
  const parts = [
    '热路径异步写 Redis，约每分钟刷库；不记录请求体与 Authorization。',
  ]
  if (usage.value?.source) parts.push(`数据源 ${usage.value.source}`)
  if (usage.value?.synced_at) parts.push(`冷库同步 ${formatTime(usage.value.synced_at)}`)
  if (usage.value?.usage_status === 'never_used') parts.push('从未使用')
  if (usage.value?.usage_status === 'stale') parts.push('闲置 ≥90 天')
  return parts.join(' · ')
})

const usageHygieneAlert = computed(() => {
  if (detail.value?.locked) return null
  const status = usage.value?.usage_status || detail.value?.usage_status
  if (status === 'never_used') {
    return {
      type: 'warning',
      text: '此 Key 从未成功调用开放 API。若已下发到 CI，请核对 Bearer 与 scopes；长期闲置建议吊销。',
    }
  }
  if (status === 'stale') {
    return {
      type: 'warning',
      text: '超过 90 天未使用。对齐行业 Access Key 卫生实践，建议确认是否仍需保留，否则轮换或吊销。',
    }
  }
  return null
})

const coveredScopes = computed(() => {
  const selected = new Set((detail.value?.scopes || []).map((s) => String(s).trim()).filter(Boolean))
  if (!selected.size) return []
  return (scopeOptions.value?.items || []).filter((it) => it?.code && selected.has(it.code))
})

const endpointDocURL = (ep) => {
  if (ep?.doc_url) return ep.doc_url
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

const openMleGuide = () => {
  window.open('/docs/api-key-mle.html', '_blank', 'noopener,noreferrer')
}

const statusOf = (record) => {
  if (record?.locked) return { status: 'danger', text: '已吊销' }
  if (record?.expired) return { status: 'warning', text: '已过期' }
  return { status: 'success', text: '有效' }
}

const formatTime = (time) => {
  if (!time) return '—'
  return new Date(time).toLocaleString('zh-CN')
}

const loadScopeCoverage = async () => {
  scopeLoading.value = true
  try {
    scopeOptions.value = await API.mcenter.ServiceAccountAPIKeyScopeOptions(
      nsId.value,
      saId.value,
    )
  } catch {
    scopeOptions.value = null
  } finally {
    scopeLoading.value = false
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    await ensurePermissionCatalog()
    const [key, sa] = await Promise.all([
      API.mcenter.ServiceAccountAPIKeyDetail(nsId.value, saId.value, keyId.value),
      API.mcenter.ServiceAccountDetail(nsId.value, saId.value).catch(() => null),
      loadScopeCoverage(),
    ])
    detail.value = key || null
    saName.value = sa?.display_name || sa?.user_name || ''
    encForceSealed.value = !!key?.encryption?.forced_seal
    if (key?.encryption?.alg) {
      encKeyAlg.value = key.encryption.alg
    }
    if (!key?.encryption?.enabled) {
      // keep ack until user re-enables
    } else {
      encAckOffline.value = false
    }
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const downloadPendingPrivate = () => {
  if (!pendingPrivatePem.value) return
  downloadTextFile(
    `api-key-${keyId.value}-${encView.value?.kid || 'enc'}-private.pem`,
    pendingPrivatePem.value,
  )
  Message.success('私钥已下载，请离线保管')
}

const enableEncryption = async () => {
  if (encEnableBlockReason.value) return
  encSaving.value = true
  const wasEnabled = !!encView.value?.enabled
  try {
    const pair = await generateMleKeyPair(encKeyAlg.value)
    pendingPrivatePem.value = pair.privatePem
    downloadTextFile(
      `api-key-${keyId.value}-private.pem`,
      pair.privatePem,
    )
    const payload = {
      public_jwk: pair.publicJwkJson,
      force_sealed_sensitive: !!encForceSealed.value,
      ack_private_key_offline: true,
    }
    const api = wasEnabled
      ? API.mcenter.RotateServiceAccountAPIKeyEncryption
      : API.mcenter.PutServiceAccountAPIKeyEncryption
    const view = await api(nsId.value, saId.value, keyId.value, payload)
    if (detail.value) detail.value.encryption = view
    encAckOffline.value = false
    Message.success(wasEnabled ? '加密公钥已轮换' : '应用层加密已启用')
    Modal.warning({
      title: '请确认已保存私钥',
      content: '私钥只在本地生成并已触发下载。服务端永不保存私钥；丢失后无法解密历史密文，只能重新注册公钥。',
      hideCancel: true,
      okText: '我已保存私钥',
    })
  } catch (e) {
    Message.error(e?.message || '启用加密失败')
  } finally {
    encSaving.value = false
  }
}

const testEncryption = async () => {
  if (encTestBlockReason.value) return
  encTesting.value = true
  try {
    encTestResult.value = await API.mcenter.TestServiceAccountAPIKeyEncryption(
      nsId.value,
      saId.value,
      keyId.value,
      {},
    )
    Message.success('已生成测试 JWE')
  } catch (e) {
    encTestResult.value = null
    Message.error(e?.message || '联调失败')
  } finally {
    encTesting.value = false
  }
}

const disableEncryption = () => {
  if (encDisableBlockReason.value) return
  Modal.warning({
    title: '关闭应用层加密',
    content: '将清除服务端公钥。已发出的密文无法由平台代解密。确认关闭？',
    hideCancel: false,
    onOk: async () => {
      encDeleting.value = true
      try {
        await API.mcenter.DeleteServiceAccountAPIKeyEncryption(
          nsId.value,
          saId.value,
          keyId.value,
        )
        pendingPrivatePem.value = ''
        encTestResult.value = null
        await loadDetail()
        Message.success('已关闭应用层加密')
      } finally {
        encDeleting.value = false
      }
    },
  })
}

const loadUsage = async () => {
  usageLoading.value = true
  try {
    usage.value = await API.mcenter.ServiceAccountAPIKeyUsage(
      nsId.value,
      saId.value,
      keyId.value,
    )
  } catch {
    usage.value = null
  } finally {
    usageLoading.value = false
  }
}

const stopUsagePoll = () => {
  if (usagePollTimer) {
    clearInterval(usagePollTimer)
    usagePollTimer = null
  }
}

const startUsagePoll = () => {
  stopUsagePoll()
  usagePollTimer = setInterval(() => {
    if (activeTab.value === 'usage') loadUsage()
  }, 15_000)
}

watch(
  activeTab,
  (tab) => {
    if (tab === 'usage') {
      loadUsage()
      startUsagePoll()
    } else {
      stopUsagePoll()
    }
  },
  { immediate: true },
)

onUnmounted(stopUsagePoll)

const linkedRotateTip = computed(() => {
  const d = detail.value
  if (!d) return '生成新明文；旧 Key 宽限 24 小时'
  const parts = []
  if (d.linked_secret_id) parts.push('交付密钥')
  if (d.linked_ops_secret_id) parts.push('运维密钥')
  if (parts.length) return `将同时更新关联${parts.join('/')}`
  return '生成新明文；旧 Key 宽限 24 小时'
})

const linkedRevokeTip = computed(() => {
  const d = detail.value
  if (!d) return '吊销后立即失效'
  const parts = []
  if (d.linked_secret_id) parts.push('交付密钥')
  if (d.linked_ops_secret_id) parts.push('运维密钥')
  if (parts.length) return `吊销后关联${parts.join('/')}将停用`
  return '吊销后立即失效'
})

const goLinkedSecret = () => {
  if (!detail.value?.linked_secret_id) return
  router.push({
    name: 'SecretDetail',
    params: { id: detail.value.linked_secret_id },
  })
}

const goLinkedOpsSecret = () => {
  if (!detail.value?.linked_ops_secret_id) return
  router.push({
    name: 'OpsSecretDetail',
    params: { id: detail.value.linked_ops_secret_id },
  })
}

const rotateKey = () => {
  const record = detail.value
  if (!record) return
  const parts = []
  if (record.linked_secret_id) {
    parts.push(`交付密钥「${record.linked_secret_name || record.linked_secret_id}」`)
  }
  if (record.linked_ops_secret_id) {
    parts.push(`运维密钥「${record.linked_ops_secret_name || record.linked_ops_secret_id}」`)
  }
  const linkedHint = parts.length ? `将同时更新 ${parts.join('、')}。` : ''
  Modal.warning({
    title: '轮换 API Key',
    content: `确认轮换「${record.name}」？将生成新明文（仅显示一次），旧 Key 宽限 24 小时。${linkedHint}`,
    hideCancel: false,
    onOk: async () => {
      rotating.value = true
      try {
        const created = await API.mcenter.RotateServiceAccountAPIKey(
          nsId.value,
          saId.value,
          record.id,
        )
        const token = created?.access_token || ''
        if (created?.linked_secret_warning) Message.warning(created.linked_secret_warning)
        Modal.info({
          title: '新 API Key（仅此一次）',
          content: token ? `请立即复制保存：\n${token}` : '轮换成功，但未返回明文。',
          hideCancel: true,
          okText: '我已保存',
        })
        await loadDetail()
        if (activeTab.value === 'usage') await loadUsage()
      } finally {
        rotating.value = false
      }
    },
  })
}

const revokeKey = () => {
  const record = detail.value
  if (!record) return
  const parts = []
  if (record.linked_secret_id) {
    parts.push(`交付密钥「${record.linked_secret_name || record.linked_secret_id}」`)
  }
  if (record.linked_ops_secret_id) {
    parts.push(`运维密钥「${record.linked_ops_secret_name || record.linked_ops_secret_id}」`)
  }
  const linkedHint = parts.length ? `${parts.join('、')} 将停用。` : ''
  Modal.warning({
    title: '吊销 API Key',
    content: `确认吊销「${record.name}」？吊销后立即失效。${linkedHint}`,
    hideCancel: false,
    onOk: async () => {
      revoking.value = true
      try {
        await API.mcenter.RevokeServiceAccountAPIKey(nsId.value, saId.value, record.id)
        Message.success('已吊销')
        await loadDetail()
      } finally {
        revoking.value = false
      }
    },
  })
}

onMounted(loadDetail)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}
.scope-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.card-block {
  margin-bottom: 8px;
}
.is-muted {
  color: var(--color-text-3);
}
.coverage-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.coverage-head .detail-block-title {
  margin: 0;
}
.coverage-head-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  min-width: 0;
}
.mle-doc-link {
  flex-shrink: 0;
}
.coverage-hint {
  margin: 6px 0 14px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.coverage-hint a {
  color: rgb(var(--primary-6));
}
.coverage-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.coverage-row {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.coverage-row.is-closed {
  opacity: 0.72;
}
.coverage-row-title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 13px;
}
.coverage-code {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}
.scope-eps {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 10px;
}
.scope-ep {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  padding: 6px 8px;
  font-size: 12px;
  color: inherit;
  text-decoration: none;
  background: var(--color-bg-2);
  border: 1px solid transparent;
}
.scope-ep.is-link:hover {
  border-color: rgb(var(--primary-6));
}
.scope-ep-method {
  font-weight: 600;
  color: rgb(var(--primary-6));
  min-width: 52px;
}
.scope-ep-path {
  font-size: 12px;
}
.scope-ep-desc {
  color: var(--color-text-3);
}
.scope-ep-more {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.mle-actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 14px;
}
.mle-btns {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.mle-test-result {
  margin-top: 14px;
}
.mle-pre {
  margin: 6px 0 0;
  padding: 10px 12px;
  font-size: 12px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  max-height: 240px;
  overflow: auto;
}
</style>
