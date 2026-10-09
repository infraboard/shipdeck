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
              <h1 class="detail-hero-title">{{ detail.display_name || detail.name }}</h1>
              <a-tag
                :color="detail.status === 'active' ? 'green' : 'gray'"
                size="medium"
              >
                {{ detail.status === 'active' ? '启用' : '停用' }}
              </a-tag>
              <a-tag v-if="languageLabel(detail.language)" color="arcoblue" size="medium">
                {{ languageLabel(detail.language) }}
              </a-tag>
              <a-tag
                v-if="techStackLabel(detail.language, detail.tech_stack)"
                color="cyan"
                size="medium"
              >
                {{ techStackLabel(detail.language, detail.tech_stack) }}
              </a-tag>
              <a-tag
                v-if="criticalityLabel(detail.criticality)"
                :color="criticalityColor(detail.criticality)"
                size="medium"
              >
                {{ criticalityLabel(detail.criticality) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              <template v-if="detail.description">{{ detail.description }}</template>
              <template v-else>
                所属应用
                <a class="app-inline-link" href="javascript:;" @click.prevent="goAppDetail">
                  {{ appLabel }}
                </a>
                下的可部署服务单元
              </template>
              <span class="hero-cd-sep">·</span>
              <a class="app-inline-link" href="javascript:;" @click.prevent="goReleaseHub">
                {{ cdChipText }}
              </a>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="openDeployTab">
              <template #icon><icon-launch /></template>
              部署
            </a-button>
            <a-button @click="goAppDetail">
              <template #icon><icon-apps /></template>
              应用详情
            </a-button>
            <PermAction code="flow.application:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button :disabled="true">
                      <template #icon><icon-copy /></template>
                      克隆
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else @click="goClone">
                  <template #icon><icon-copy /></template>
                  克隆
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.application:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">
                      <template #icon><icon-edit /></template>
                      编辑
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else type="primary" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">服务信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">标识</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">展示名称</div>
                          <div class="detail-field-value">{{ detail.display_name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">业务关键级</div>
                          <div class="detail-field-value">
                            <a-tag
                              size="small"
                              :color="criticalityColor(detail.criticality)"
                            >
                              {{ criticalityLabel(detail.criticality) }}
                            </a-tag>
                            <div
                              v-if="criticalityDesc(detail.criticality)"
                              class="crit-desc"
                            >
                              {{ criticalityDesc(detail.criticality) }}
                            </div>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">仓库内路径</div>
                          <div class="detail-field-value"><code>{{ detail.path || '/' }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">端口</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.port }">
                            {{ detail.port || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">健康检查</div>
                          <div class="detail-field-value">
                            <code>{{ detail.health_check || '/healthz' }}</code>
                            <div class="crit-desc">
                              {{
                                detail.health_check
                                  ? '已配置。工作负载就绪检查与网关主动检查都走这条路径。'
                                  : '未填写，使用默认 /healthz。网关要等这里或部署单元写了路径，才会按它摘除节点。'
                              }}
                            </div>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.status === 'active' ? 'success' : 'default'"
                              :text="detail.status === 'active' ? '启用' : '停用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || app?.namespace || 'default' }}</code>
                          </div>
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
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.description }"
                          >
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">构建配置</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">语言</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.language }"
                          >
                            {{ languageLabel(detail.language) || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">技术栈</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.tech_stack }"
                          >
                            {{ techStackLabel(detail.language, detail.tech_stack) || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">构建命令</div>
                          <div
                            class="detail-field-value service-cmd"
                            :class="{ 'is-muted': !detail.build_command }"
                          >
                            {{ detail.build_command || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Dockerfile</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.dockerfile_path }"
                          >
                            {{ detail.dockerfile_path || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">构建上下文</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.build_context }"
                          >
                            {{ detail.build_context || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">产物路径</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.artifact_path }"
                          >
                            {{ detail.artifact_path || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="deploy" title="部署信息">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="各环境部署"
                    subtitle="看这个服务在每个环境的单元、健康、流量和访问地址。名称进入单元详情。"
                  >
                    <template #actions>
                      <a-button :loading="unitsLoading" @click="loadUnits">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                      <a-button type="outline" @click="goUnitList()">
                        服务部署列表
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="环境" :value="envGroups.length" highlight>
                        <template #icon><icon-cloud /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="部署单元" :value="unitTotal">
                        <template #icon><icon-storage /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="健康" :value="healthyUnitCount">
                        <template #icon><icon-check-circle /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="流量">
                        <a-tag v-if="servingUnitCount" size="small" color="green">
                          承接 {{ servingUnitCount }}
                        </a-tag>
                        <a-tag v-if="attentionUnitCount" size="small" color="orangered">
                          需关注 {{ attentionUnitCount }}
                        </a-tag>
                        <span v-if="!unitItems.length" class="is-muted deploy-status-hint">
                          还没有部署单元
                        </span>
                        <span
                          v-else-if="!attentionUnitCount && healthyUnitCount === unitItems.length"
                          class="is-muted deploy-status-hint"
                        >
                          全部健康
                        </span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-block deploy-table-block">
                    <a-table
                      :data="deployRows"
                      :columns="deployColumns"
                      :loading="unitsLoading"
                      :pagination="false"
                      :bordered="false"
                      row-key="id"
                      size="small"
                    >
                      <template #empty>
                        <a-empty description="还没有部署单元">
                          <a-button type="primary" @click="goUnitList()">
                            去服务部署
                          </a-button>
                        </a-empty>
                      </template>
                      <template #env="{ record }">
                        <a
                          class="primary-link"
                          href="javascript:;"
                          @click.prevent="goUnitList(record.environment_id)"
                        >
                          {{ record.env_name || '环境' }}
                        </a>
                      </template>
                      <template #name="{ record }">
                        <div class="name-cell">
                          <a class="primary-link" href="javascript:;" @click.prevent="goUnit(record)">
                            {{ record.name }}
                          </a>
                          <span v-if="unitLaneHint(record)" class="muted-text">
                            {{ unitLaneHint(record) }}
                          </span>
                        </div>
                      </template>
                      <template #health="{ record }">
                        <a-tag size="small" :color="deployUnitHealthColor(record.health)">
                          {{ deployUnitHealthLabel(record.health) }}
                        </a-tag>
                      </template>
                      <template #replicas="{ record }">
                        <span class="deploy-replicas">
                          {{ record.ready_replicas ?? 0 }} / {{ record.desired_replicas ?? 0 }}
                        </span>
                      </template>
                      <template #traffic="{ record }">
                        <a-tag
                          v-if="record.traffic_binding || record.lane_id"
                          size="small"
                          :color="record.traffic_binding?.is_active ? 'green' : 'gray'"
                        >
                          {{ record.traffic_binding?.is_active ? '承接' : '未承接' }}
                        </a-tag>
                        <span v-else class="muted-text">—</span>
                      </template>
                      <template #access="{ record }">
                        <a
                          v-if="record.access?.url && !accessEntryUnreachable(record)"
                          class="deploy-access"
                          :href="record.access.url"
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {{ record.access.url }}
                        </a>
                        <span v-else-if="accessEntryUnreachable(record)" class="muted-text access-unreachable">
                          {{ accessEntryUnreachable(record) }}
                        </span>
                        <span v-else class="muted-text">{{ accessEmptyLabel(record) }}</span>
                      </template>
                      <template #profile="{ record }">
                        <div class="name-cell">
                          <span>{{ deployUnitReleaseShapeLabel(record.release_shape) || '-' }}</span>
                          <span v-if="record.slot_role" class="muted-text">
                            {{ deployUnitSlotRoleLabel(record.slot_role) }}
                          </span>
                        </div>
                      </template>
                      <template #phase="{ record }">
                        <a-tag size="small" :color="deployUnitPhaseColor(record.phase || 'pending')">
                          {{ deployUnitPhaseLabel(record.phase || 'pending') }}
                        </a-tag>
                      </template>
                      <template #last_release="{ record }">
                        <a
                          v-if="record.last_release && lastReleaseListRoute(record)"
                          class="last-release-cell"
                          href="javascript:;"
                          @click.prevent="goLastRelease(record)"
                        >
                          <a-tag size="small" :color="deployUnitLastReleaseColor(record.last_release.outcome)">
                            {{ deployUnitLastReleaseLabel(record.last_release.outcome) }}
                          </a-tag>
                          <span v-if="record.last_release.completed_at" class="last-release-time">
                            {{ formatDeployUnitRelativeTime(record.last_release.completed_at) }}
                          </span>
                        </a>
                        <span v-else-if="record.last_release" class="muted-text">
                          {{ deployUnitLastReleaseLabel(record.last_release.outcome) }}
                        </span>
                        <span v-else class="muted-text">尚未发布</span>
                      </template>
                    </a-table>
                    <p v-if="unitTotal > unitItems.length" class="deploy-more">
                      共 {{ unitTotal }} 个单元，这里展示前 {{ unitItems.length }} 个，其余到服务部署列表查看。
                    </p>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :application-id="appId"
                    :service-id="serviceId"
                    :show-toolbar="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="服务不存在或无权访问" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  IconApps,
  IconCheckCircle,
  IconCloud,
  IconCopy,
  IconEdit,
  IconLaunch,
  IconLeft,
  IconRefresh,
  IconStorage,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { languageLabel, techStackLabel } from '@/utils/serviceLanguage'
import {
  criticalityLabel,
  criticalityColor,
  criticalityDesc,
  ensureApplicationCatalog,
} from '@/utils/application'
import { applicationReleaseOpenBlockers } from '@/utils/applicationRelease'
import {
  deployUnitHealthColor,
  deployUnitHealthLabel,
  deployUnitLastReleaseColor,
  deployUnitLastReleaseLabel,
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
  ensureDeployUnitCatalog,
  formatDeployUnitRelativeTime,
  groupDeployUnitsByEnvironment,
  lastReleaseListRoute,
} from '@/utils/deployUnit'

const route = useRoute()
const router = useRouter()

const appId = computed(() => route.params.id)
const serviceId = computed(() => route.params.serviceId)

const { goBack } = useFootprintBack({
  name: 'AppDetail',
  params: { id: route.params.id },
  query: { tab: 'services' },
})

const loading = ref(false)
const detail = ref(null)
const app = ref(null)
const { activeTab } = useTabAnchor(['basic', 'deploy', 'events'])
const cdChip = ref({ ready: 0, missing: 0, lane: 0, other: 0, total: 0 })
const unitsLoading = ref(false)
const unitItems = ref([])
const unitTotal = ref(0)

const envGroups = computed(() => groupDeployUnitsByEnvironment(unitItems.value))
const deployRows = computed(() => envGroups.value.flatMap((group) => group.units))
const healthyUnitCount = computed(
  () => unitItems.value.filter((unit) => unit.health === 'healthy').length,
)
const servingUnitCount = computed(
  () => unitItems.value.filter((unit) => unit.traffic_binding?.is_active).length,
)
const attentionUnitCount = computed(
  () => unitItems.value.filter((unit) => unit.health === 'degraded' || unit.health === 'failed').length,
)

const deployColumns = [
  { title: '环境', slotName: 'env', width: 120 },
  { title: '部署单元', slotName: 'name', width: 220 },
  { title: '健康', slotName: 'health', width: 88 },
  { title: '就绪', slotName: 'replicas', width: 88 },
  { title: '流量', slotName: 'traffic', width: 88 },
  { title: '访问地址', slotName: 'access', width: 240 },
  { title: '发布形态', slotName: 'profile', width: 160 },
  { title: '运行态', slotName: 'phase', width: 100 },
  { title: '最近发布', slotName: 'last_release', width: 108 },
]

const serviceListLabel = computed(
  () => detail.value?.display_name || detail.value?.name || '',
)

const appLabel = computed(() => app.value?.display_name || app.value?.name || appId.value)

const cdChipText = computed(() => {
  const s = cdChip.value
  if (!s.total) return '查看发布就绪'
  const parts = [`${s.ready} 个环境已就绪`]
  if (s.missing) parts.push(`${s.missing} 缺单元`)
  if (s.lane) parts.push(`${s.lane} 缺槽`)
  if (s.other) parts.push(`${s.other} 未就绪`)
  return parts.join(' / ')
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goEdit = () => {
  router.push({
    name: 'AppServiceEdit',
    params: { id: appId.value, serviceId: serviceId.value },
  })
}

const goClone = () => {
  router.push({
    name: 'AppServiceCreate',
    params: { id: appId.value },
    query: { cloneFrom: serviceId.value },
  })
}

const goAppDetail = () => {
  router.push({
    name: 'AppDetail',
    params: { id: appId.value },
    query: { tab: 'services' },
  })
}

const goReleaseHub = () => {
  router.push({
    name: 'AppDetail',
    params: { id: appId.value },
    query: { tab: 'release', service: serviceId.value },
  })
}

const openDeployTab = () => {
  activeTab.value = 'deploy'
}

const unitLaneHint = (record) => {
  const parts = []
  if (record?.slot_role) parts.push(deployUnitSlotRoleLabel(record.slot_role))
  if (record?.lane_id) parts.push(record.lane_id)
  return parts.join(' · ')
}

const accessEmptyLabel = (record) => {
  const blocker = record?.access?.blocker
  if (blocker === 'not_applicable') return '无南北向入口'
  if (blocker === 'gateway_missing') return '环境还没有网关'
  if (blocker === 'exposure_off') return '未对外暴露'
  return '—'
}

// 入口地址是**环境内地址**（被接入环境的网关被登记成集群内地址）⇒ 用户打不开，
// 列表里**不当成入口**（不渲染成链接 ✗），只说明原因 ✓（见 CLUSTER_AGENT_ARCHITECTURE §10.0 / A43）。
const accessEntryUnreachable = (record) => String(record?.access?.entry_unreachable || '').trim()

const goLastRelease = (record) => {
  const to = lastReleaseListRoute(record)
  if (to) router.push(to)
}

const goUnit = (record) => {
  if (!record?.id) return
  router.push({ name: 'DeployUnitDetail', params: { id: record.id } })
}

const goUnitList = (environmentId) => {
  const query = { service_id: serviceId.value }
  const label = serviceListLabel.value
  if (label) query.service = label
  if (environmentId) query.environment_id = environmentId
  router.push({ name: 'DeployManage', query })
}

const loadUnits = async () => {
  if (!serviceId.value) return
  unitsLoading.value = true
  try {
    await ensureDeployUnitCatalog()
    const resp = await API.mdeploy.DeployUnitList({
      service_id: serviceId.value,
      page_size: 100,
      page_number: 1,
    })
    unitItems.value = resp?.items || []
    unitTotal.value = resp?.total || 0
  } catch {
    unitItems.value = []
    unitTotal.value = 0
  } finally {
    unitsLoading.value = false
  }
}

const loadCdChip = async () => {
  if (!appId.value || !serviceId.value) return
  try {
    const readyResp = await API.mdeploy.ApplicationReleaseCDReadiness({
      application_id: appId.value,
      service_id: serviceId.value,
    })
    const items = readyResp?.items || []
    let ready = 0
    let missing = 0
    let lane = 0
    let other = 0
    for (const row of items) {
      const codes = applicationReleaseOpenBlockers(row).map((b) => b.code)
      if (!codes.length) ready += 1
      else if (codes.includes('missing_unit')) missing += 1
      else if (codes.includes('lane_incomplete')) lane += 1
      else other += 1
    }
    cdChip.value = { ready, missing, lane, other, total: items.length }
  } catch {
    cdChip.value = { ready: 0, missing: 0, lane: 0, other: 0, total: 0 }
  }
}

const loadDetail = async () => {
  try {
    loading.value = true
    await ensureApplicationCatalog()
    const [svc, application] = await Promise.all([
      API.flow.AppServiceDetail(appId.value, serviceId.value),
      API.flow.ApplicationDetail(appId.value).catch(() => null),
    ])
    detail.value = svc
    app.value = application
    await Promise.all([loadCdChip(), loadUnits()])
  } catch {
    detail.value = null
    app.value = null
    unitItems.value = []
    unitTotal.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.disabled-btn-wrap {
  display: inline-block;
}

.service-cmd {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  word-break: break-all;
}

.app-inline-link {
  color: rgb(var(--link-6));
  text-decoration: none;
  cursor: pointer;
}

.app-inline-link:hover {
  color: rgb(var(--link-5));
}

.hero-cd-sep {
  margin: 0 8px;
  color: var(--color-text-3);
}

.is-muted {
  color: var(--color-text-3);
}

.crit-desc {
  margin-top: 6px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
}

.deploy-table-block {
  padding: 0;
  overflow: hidden;
}

.deploy-status-hint {
  font-size: 12px;
}

.deploy-replicas {
  font-variant-numeric: tabular-nums;
}

.deploy-access {
  display: inline-block;
  max-width: 220px;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: rgb(var(--link-6));
  text-overflow: ellipsis;
  white-space: nowrap;
  text-decoration: none;
  vertical-align: bottom;
}

.deploy-access:hover {
  text-decoration: underline;
}

/* 入口不可用（环境内地址）：列表里不伪装成可点入口 ✓，用警示色 + 一行说明 ✓。 */
.access-unreachable {
  display: inline-block;
  max-width: 220px;
  color: rgb(var(--orange-6));
  font-size: 12px;
  line-height: 1.4;
  white-space: normal;
}

.deploy-more {
  margin: 0;
  padding: 10px 16px 12px;
  font-size: 12px;
  color: var(--color-text-3);
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}

.last-release-cell {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  color: inherit;
  text-decoration: none;
}

.last-release-cell :deep(.arco-tag) {
  margin: 0;
}

.last-release-time {
  color: var(--color-text-3);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  line-height: 18px;
  white-space: nowrap;
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>
