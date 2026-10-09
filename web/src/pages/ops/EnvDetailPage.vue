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
              <h1 class="detail-hero-title">{{ envDisplayTitle(detail) }}</h1>
              <span class="hero-status-with-tip">
                <a-tag :color="envStatusTagColor(detail.status)" size="medium">
                  {{ envStatusLabel(detail.status) }}
                </a-tag>
                <a-popover
                  trigger="click"
                  position="bl"
                  :content-style="{ padding: '12px 14px', maxWidth: '440px' }"
                >
                  <span
                    class="status-tip-trigger"
                    role="button"
                    tabindex="0"
                    aria-label="查看生命周期状态说明"
                  >
                    <icon-question-circle class="status-tip-icon" />
                  </span>
                  <template #content>
                    <div class="status-guide-pop">
                      <div class="status-guide-pop-title">生命周期状态说明</div>
                      <p class="status-guide-pop-path">{{ ENV_LIFECYCLE_TOOLTIP }}</p>
                      <div
                        v-for="opt in ENV_STATUS_OPTIONS"
                        :key="opt.value"
                        class="status-guide-pop-item"
                        :class="{ 'is-current': normalizeEnvStatus(detail.status) === opt.value }"
                      >
                        <div class="status-guide-pop-label">
                          {{ opt.label }}
                          <span v-if="opt.hint" class="status-guide-pop-hint">{{ opt.hint }}</span>
                          <a-tag
                            v-if="normalizeEnvStatus(detail.status) === opt.value"
                            size="small"
                            color="arcoblue"
                            class="status-guide-pop-current"
                          >
                            当前
                          </a-tag>
                        </div>
                        <div class="status-guide-pop-detail">{{ opt.detail }}</div>
                      </div>
                    </div>
                  </template>
                </a-popover>
              </span>
              <a-tag color="arcoblue" size="medium">{{ envTypeLabel(detail.type) }}</a-tag>
              <a-tag
                v-if="detail.purpose && detail.purpose !== 'general'"
                color="cyan"
                size="medium"
              >
                {{ envPurposeLabel(detail.purpose) }}
              </a-tag>
              <a-tag v-if="detail.is_production" color="orangered" size="medium">生产级</a-tag>
              <a-tag v-if="detail.is_platform_env" color="purple" size="medium">Shipdeck 自身环境</a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ heroSummary }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <EnvLifecycleActions :env="detail" @updated="onLifecycleUpdated" />
            <PermAction code="cmdb.env:manage">
              <template #default="{ disabled }">
                <a-button :disabled="disabled" @click="goClone">
                  <template #icon><icon-copy /></template>
                  克隆
                </a-button>
              </template>
            </PermAction>
            <PermAction code="cmdb.env:manage">
              <template #default="{ disabled }">
                <a-button
                  :type="hasLifecycleActions ? undefined : 'primary'"
                  :disabled="disabled"
                  @click="goEdit"
                >
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <EnvStatusNotice :env="detail" :migrate-env="migrateEnv" />
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">标识</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">编码</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">展示名称</div>
                          <div class="detail-field-value">{{ detail.display_name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">类型</div>
                          <div class="detail-field-value">{{ envTypeLabel(detail.type) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">用途</div>
                          <div class="detail-field-value">{{ envPurposeLabel(detail.purpose) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="envStatusBadge(detail.status)"
                              :text="envStatusLabel(detail.status)"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">可见性</div>
                          <div class="detail-field-value">
                            {{ envVisibilityLabel(detail.visibility) }}
                          </div>
                        </div>
                        <div
                          v-if="detail.visibility === 'private'"
                          class="detail-field is-full"
                        >
                          <div class="detail-field-label">可用空间</div>
                          <div class="detail-field-value">
                            {{ (detail.visible_namespaces || []).join(', ') || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">环境公告</div>
                          <div class="detail-field-value">
                            <MarkdownView
                              :content="detail.description"
                              empty-text="暂无环境公告"
                            />
                          </div>
                        </div>
                      </div>
                    </section>

                    <section
                      v-if="
                        detail.status === 'sunsetting' ||
                        detail.status === 'deprecating' ||
                        detail.deprecation_notice
                      "
                      class="detail-block"
                    >
                      <h3 class="detail-block-title">即将关闭</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">关闭公告</div>
                          <div class="detail-field-value">
                            <MarkdownView
                              :content="detail.deprecation_notice"
                              empty-text="-"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">建议迁移环境</div>
                          <div class="detail-field-value">
                            <template v-if="migrateEnv">
                              {{ envDisplayTitle(migrateEnv) }}
                              <span class="is-muted">（{{ migrateEnv.name }}）</span>
                            </template>
                            <template v-else>
                              {{ detail.migrate_to || '-' }}
                            </template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">计划关闭时间</div>
                          <div class="detail-field-value">
                            {{ formatTime(detail.sunset_at) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">关闭策略</div>
                          <div class="detail-field-value">
                            {{ envDeprecationPolicyLabel(detail.deprecation_policy || 'warn') }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">生命周期与资源</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">生产周期</div>
                          <div class="detail-field-value">
                            <div class="lifecycle-path">
                              筹备中 → 可用 → 即将关闭 → 已关闭 → 已归档
                            </div>
                            <EnvLifecycleGuide :current-status="detail.status" />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">当前状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="envStatusBadge(detail.status)"
                              :text="envStatusLabel(detail.status)"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">资源释放</div>
                          <div class="detail-field-value">
                            {{ envResourceReleaseLabel(detail.resource_release_status || 'none') }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">释放时间</div>
                          <div class="detail-field-value">
                            {{ formatTime(detail.resource_released_at) }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">释放备注</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.resource_release_note }"
                          >
                            {{ detail.resource_release_note || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">运行平台</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">平台类型</div>
                          <div class="detail-field-value">
                            {{ envProviderLabel(detail.provider) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">主地域</div>
                          <div class="detail-field-value">{{ detail.region || '-' }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">资源地域列表</div>
                          <div class="detail-field-value">
                            <template v-if="resourceRegionsDisplay.length">
                              <a-space wrap>
                                <a-tag
                                  v-for="r in resourceRegionsDisplay"
                                  :key="r"
                                  size="small"
                                  color="arcoblue"
                                >
                                  {{ r }}
                                </a-tag>
                              </a-space>
                            </template>
                            <template v-else>-</template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">可用区</div>
                          <div class="detail-field-value">{{ detail.zone || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">云账号 / 项目</div>
                          <div class="detail-field-value">{{ detail.account_id || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">云账号密钥</div>
                          <div class="detail-field-value">
                            <template v-if="detail.cloud_account_secret_id">
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="goCloudSecret"
                              >
                                {{ cloudSecretName || '已关联密钥' }}
                              </a>
                              <a-tag
                                v-if="cloudSecretLevel"
                                size="small"
                                :color="secretSecurityLevelColor(cloudSecretLevel)"
                                style="margin-left: 8px"
                              >
                                {{ secretSecurityLevelLabel(cloudSecretLevel) }}
                              </a-tag>
                            </template>
                            <template v-else>
                              <span class="is-muted">未关联</span>
                              <a-button type="text" size="mini" @click="goLinkCloudSecret">
                                去关联
                              </a-button>
                            </template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">VPC / 网络</div>
                          <div class="detail-field-value">{{ detail.vpc_id || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">控制台</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.console_url"
                              :href="detail.console_url"
                              target="_blank"
                              rel="noopener"
                            >
                              {{ detail.console_url }}
                            </a>
                            <span v-else>-</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">运行面（公共设施）</div>
                          <div class="detail-field-value">
                            kubernetes 设施
                            {{ (detail.cluster_refs || []).length }} 套（索引）
                            <a-button
                              type="text"
                              size="mini"
                              @click="activeTab = 'facilities'"
                            >
                              管理公共设施
                            </a-button>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">治理</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">生产级</div>
                          <div class="detail-field-value">
                            {{ detail.is_production ? '是' : '否' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Shipdeck 自身环境</div>
                          <div class="detail-field-value">
                            {{ detail.is_platform_env ? '是（网关算内部）' : '否（网关算外部）' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">部署需审批</div>
                          <div class="detail-field-value">
                            {{ detail.require_approval ? '是' : '否' }}
                          </div>
                        </div>
                        <template v-if="detail.require_approval">
                          <div class="detail-field is-full">
                            <div class="detail-field-label">审批角色</div>
                            <div class="detail-field-value">
                              <a-space v-if="(detail.approver_roles || []).length" wrap>
                                <a-tag
                                  v-for="r in detail.approver_roles"
                                  :key="r"
                                  size="small"
                                >
                                  {{ sodRoleLabel(r) }}
                                </a-tag>
                              </a-space>
                              <span v-else class="is-muted">默认（空间管理员 / 业务运维）</span>
                            </div>
                          </div>
                          <div class="detail-field is-full">
                            <div class="detail-field-label">执行角色</div>
                            <div class="detail-field-value">
                              <a-space v-if="(detail.executor_roles || []).length" wrap>
                                <a-tag
                                  v-for="r in detail.executor_roles"
                                  :key="r"
                                  size="small"
                                >
                                  {{ sodRoleLabel(r) }}
                                </a-tag>
                              </a-space>
                              <span v-else class="is-muted">默认（开发 / 运维 / 空间管理员）</span>
                            </div>
                          </div>
                          <div class="detail-field">
                            <div class="detail-field-label">禁止创建人自批</div>
                            <div class="detail-field-value">
                              {{ detail.forbid_self_approve !== false ? '是' : '否' }}
                            </div>
                          </div>
                        </template>
                        <div class="detail-field">
                          <div class="detail-field-label">允许调试</div>
                          <div class="detail-field-value">
                            {{ detail.allow_debug ? '是' : '否' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">排序</div>
                          <div class="detail-field-value">{{ detail.sort_order ?? 0 }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">负责人</div>
                          <div class="detail-field-value">
                            <a-space v-if="ownerList.length" wrap>
                              <a-tag
                                v-for="(name, idx) in ownerList"
                                :key="name"
                                size="small"
                                :color="idx === 0 ? 'orangered' : 'arcoblue'"
                              >
                                {{ name }}{{ idx === 0 ? '（主）' : '' }}
                              </a-tag>
                            </a-space>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">负责团队</div>
                          <div class="detail-field-value">{{ detail.owner_team || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新人</div>
                          <div class="detail-field-value">{{ detail.update_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.update_at) }}</div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="deploy-stats" title="部署统计">
                <div class="detail-tab-panel">
                  <DeployStatsPanel
                    v-if="activeTab === 'deploy-stats'"
                    mode="env"
                    :environment-id="String(route.params.id || '')"
                  />
                </div>
              </a-tab-pane>

              <a-tab-pane key="facilities" title="公共设施">
                <div class="detail-tab-panel">
                  <EnvFacilityPanel
                    :environment-id="String(route.params.id || '')"
                    :is-production="Boolean(detail?.is_production)"
                  />
                </div>
              </a-tab-pane>

              <a-tab-pane key="templates" title="部署模版">
                <div class="detail-tab-panel">
                  <EnvDeployTemplatePanel :environment-id="String(route.params.id || '')" />
                </div>
              </a-tab-pane>

              <a-tab-pane key="specs" title="部署规格">
                <div class="detail-tab-panel">
                  <EnvDeploySpecPanel :environment-id="String(route.params.id || '')" />
                </div>
              </a-tab-pane>

              <a-tab-pane key="artifacts" title="部署制品">
                <div class="detail-tab-panel">
                  <EnvArtifactPanel :environment-id="String(route.params.id || '')" />
                </div>
              </a-tab-pane>

              <a-tab-pane key="asset-sync" title="资产同步">
                <div class="detail-tab-panel">
                  <EnvAssetSyncPanel
                    :environment-id="String(route.params.id || '')"
                    @goto-facilities="activeTab = 'facilities'"
                  />
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :environment-id="String(route.params.id || '')"
                    show-overview-header
                    kind-filterable
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="环境不存在" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconCopy, IconEdit, IconLeft, IconQuestionCircle } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DeployStatsPanel from '@/components/DeployStatsPanel.vue'
import EnvArtifactPanel from '@/components/EnvArtifactPanel.vue'
import EnvLifecycleActions from '@/components/EnvLifecycleActions.vue'
import PermAction from '@/components/PermAction.vue'
import EnvAssetSyncPanel from '@/components/EnvAssetSyncPanel.vue'
import EnvDeploySpecPanel from '@/components/EnvDeploySpecPanel.vue'
import EnvDeployTemplatePanel from '@/components/EnvDeployTemplatePanel.vue'
import EnvFacilityPanel from '@/components/EnvFacilityPanel.vue'
import EnvLifecycleGuide from '@/components/EnvLifecycleGuide.vue'
import EnvStatusNotice from '@/components/EnvStatusNotice.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  ENV_LIFECYCLE_TOOLTIP,
  ENV_STATUS_OPTIONS,
  ensureEnvironmentCatalog,
  envDeprecationPolicyLabel,
  envDisplayTitle,
  envProviderLabel,
  envPurposeLabel,
  envResourceReleaseLabel,
  envStatusBadge,
  envStatusLabel,
  envStatusTagColor,
  envStatusTransitionActions,
  envTypeLabel,
  envVisibilityLabel,
  normalizeEnvStatus,
  sodRoleLabel,
} from '@/utils/environment'
import {
  ensureSecretCatalog,
  secretSecurityLevelColor,
  secretSecurityLevelLabel,
} from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'EnvManage' })
const { activeTab } = useTabAnchor(['basic', 'deploy-stats', 'facilities', 'templates', 'specs', 'artifacts', 'asset-sync', 'events'])

const loading = ref(false)
const detail = ref(null)
const migrateEnv = ref(null)
const cloudSecretName = ref('')
const cloudSecretLevel = ref('')

const ownerList = computed(() => {
  const d = detail.value
  if (!d) return []
  if (Array.isArray(d.owners) && d.owners.length) return d.owners
  if (d.owner) return [d.owner]
  return []
})

const resourceRegionsDisplay = computed(() => {
  const d = detail.value
  if (!d) return []
  const out = []
  const seen = new Set()
  const push = (v) => {
    const s = String(v || '').trim()
    if (!s || seen.has(s)) return
    seen.add(s)
    out.push(s)
  }
  ;(Array.isArray(d.resource_regions) ? d.resource_regions : []).forEach(push)
  push(d.region)
  return out
})

const heroSummary = computed(() => {
  const raw = String(detail.value?.description || '').trim()
  if (!raw) return '暂无环境公告'
  // Hero 仅展示纯文本摘要，完整 Markdown 见基础信息「环境公告」
  const plain = raw
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`[^`]*`/g, ' ')
    .replace(/!\[[^\]]*]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]*)]\([^)]*\)/g, '$1')
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/[*_~>#-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  if (!plain) return '暂无环境公告'
  return plain.length > 120 ? `${plain.slice(0, 120)}…` : plain
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const hasLifecycleActions = computed(
  () => envStatusTransitionActions(detail.value?.status).length > 0,
)

const onLifecycleUpdated = async (updated) => {
  if (updated?.id) {
    detail.value = updated
    const migrateTo = updated.migrate_to
    if (migrateTo) {
      try {
        migrateEnv.value = await API.cmdb.EnvironmentDetail(migrateTo)
      } catch {
        migrateEnv.value = null
      }
    } else {
      migrateEnv.value = null
    }
    return
  }
  await loadDetail()
}

const goEdit = () => {
  router.push({ name: 'EnvEdit', params: { id: route.params.id } })
}

const goClone = () => {
  router.push({
    name: 'EnvCreate',
    query: { clone: String(route.params.id || '') },
  })
}

const goLinkCloudSecret = () => {
  router.push({
    name: 'EnvEdit',
    params: { id: route.params.id },
    query: { focus: 'cloud_account_secret' },
  })
}

const goCloudSecret = () => {
  const id = detail.value?.cloud_account_secret_id
  if (!id) return
  router.push({ name: 'OpsSecretDetail', params: { id } })
}

const loadCloudSecret = async (secretId) => {
  cloudSecretName.value = ''
  cloudSecretLevel.value = ''
  if (!secretId) return
  try {
    const s = await API.flow.SecretDetail(secretId)
    cloudSecretName.value = s?.secret_name || ''
    cloudSecretLevel.value = s?.security_level || ''
  } catch {
    cloudSecretName.value = ''
    cloudSecretLevel.value = ''
  }
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.cmdb.EnvironmentDetail(route.params.id)
    migrateEnv.value = null
    const migrateTo = detail.value?.migrate_to
    if (migrateTo) {
      try {
        migrateEnv.value = await API.cmdb.EnvironmentDetail(migrateTo)
      } catch {
        migrateEnv.value = null
      }
    }
    await loadCloudSecret(detail.value?.cloud_account_secret_id)
  } catch {
    detail.value = null
    migrateEnv.value = null
    cloudSecretName.value = ''
    cloudSecretLevel.value = ''
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await Promise.all([ensureEnvironmentCatalog(), ensureSecretCatalog()])
  await loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.hero-status-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.status-tip-trigger {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  line-height: 1;
  outline: none;
}

.status-tip-icon {
  color: var(--color-text-3);
  font-size: 15px;
  transition: color 0.15s ease;
}

.status-tip-trigger:hover .status-tip-icon,
.status-tip-trigger:focus-visible .status-tip-icon {
  color: rgb(var(--primary-6));
}

.lifecycle-path {
  margin-bottom: 10px;
  font-weight: 500;
}

.lifecycle-path + :deep(.env-lifecycle-guide) {
  width: 100%;
  max-width: 100%;
}

.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}

.primary-link:hover {
  text-decoration: underline;
}

.is-muted {
  color: var(--color-text-3);
}
</style>

<!-- popover 内容 teleport 到 body，需非 scoped -->
<style>
.status-guide-pop-title {
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-path {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.status-guide-pop-item {
  padding: 8px 0;
  border-top: 1px solid var(--color-border-2);
}

.status-guide-pop-item:first-of-type {
  border-top: none;
  padding-top: 0;
}

.status-guide-pop-item.is-current .status-guide-pop-label {
  color: rgb(var(--primary-6));
}

.status-guide-pop-label {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-guide-pop-hint {
  font-weight: 400;
  font-size: 12px;
  color: var(--color-text-3);
}

.status-guide-pop-current {
  margin: 0;
}

.status-guide-pop-detail {
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
  word-break: break-word;
}

.status-guide-pop-item.is-current .status-guide-pop-detail {
  color: var(--color-text-1);
}
</style>
