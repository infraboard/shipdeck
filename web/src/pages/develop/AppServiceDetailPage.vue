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
                      <div class="env-units-head">
                        <h3 class="detail-block-title">各环境部署</h3>
                        <a
                          class="app-inline-link"
                          href="javascript:;"
                          @click.prevent="goUnitList()"
                        >
                          在服务部署中查看全部
                        </a>
                      </div>
                      <p class="env-units-hint">
                        发版看上方「发布就绪」；这里看这个服务在各环境是否还活着。
                      </p>
                      <a-spin :loading="unitsLoading" class="env-units-spin">
                        <a-empty
                          v-if="!envGroups.length && !unitsLoading"
                          description="还没有部署单元"
                        >
                          <a-button type="primary" @click="goUnitList()">
                            去服务部署
                          </a-button>
                        </a-empty>
                        <div v-else-if="envGroups.length" class="env-unit-groups">
                          <div
                            v-for="group in envGroups"
                            :key="group.environment_id || group.env_name"
                            class="env-unit-row"
                          >
                            <a
                              class="env-unit-env"
                              href="javascript:;"
                              @click.prevent="goUnitList(group.environment_id)"
                            >
                              {{ group.env_name || '环境' }}
                            </a>
                            <div class="env-unit-chips">
                              <a
                                v-for="u in group.units"
                                :key="u.id"
                                class="env-unit-chip"
                                href="javascript:;"
                                @click.prevent="goUnit(u)"
                              >
                                <a-tag size="small" :color="deployUnitHealthColor(u.health)">
                                  {{ deployUnitHealthLabel(u.health) }}
                                </a-tag>
                                <span class="env-unit-name">{{ u.name }}</span>
                                <a-tag
                                  v-if="u.traffic_binding || u.lane_id"
                                  size="small"
                                  :color="u.traffic_binding?.is_active ? 'green' : 'gray'"
                                >
                                  {{ u.traffic_binding?.is_active ? '承接' : '未承接' }}
                                </a-tag>
                              </a>
                            </div>
                          </div>
                          <p v-if="unitTotal > unitItems.length" class="env-units-more">
                            共 {{ unitTotal }} 个单元，其余在服务部署列表查看。
                          </p>
                        </div>
                      </a-spin>
                    </section>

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
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.health_check }"
                          >
                            <code v-if="detail.health_check">{{ detail.health_check }}</code>
                            <template v-else>-</template>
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
import { IconApps, IconCopy, IconEdit, IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import PermAction from '@/components/PermAction.vue'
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
  ensureDeployUnitCatalog,
  groupDeployUnitsByEnvironment,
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
const { activeTab } = useTabAnchor(['basic', 'events'])
const cdChip = ref({ ready: 0, missing: 0, lane: 0, other: 0, total: 0 })
const unitsLoading = ref(false)
const unitItems = ref([])
const unitTotal = ref(0)

const envGroups = computed(() => groupDeployUnitsByEnvironment(unitItems.value))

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
      page_size: 50,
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

.env-units-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 6px;
}

.env-units-head .detail-block-title {
  margin: 0;
}

.env-units-hint {
  margin: 0 0 12px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
}

.env-units-spin {
  display: block;
  min-height: 48px;
}

.env-unit-groups {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.env-unit-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.env-unit-env {
  flex: 0 0 96px;
  padding-top: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  text-decoration: none;
}

.env-unit-env:hover {
  color: rgb(var(--link-6));
}

.env-unit-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
}

.env-unit-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 100%;
  padding: 4px 8px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: inherit;
  text-decoration: none;
}

.env-unit-chip:hover {
  border-color: rgb(var(--primary-6));
}

.env-unit-name {
  max-width: 220px;
  overflow: hidden;
  font-size: 13px;
  color: var(--color-text-1);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.env-units-more {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>
