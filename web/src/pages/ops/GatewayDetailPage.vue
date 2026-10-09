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
              <a-tag :color="facilityStatusTagColor(detail.status)" size="medium">
                {{ facilityStatusLabel(detail.status) }}
              </a-tag>
              <a-tag :color="gatewayShareModeColor(detail.share_mode)" size="medium">
                {{ gatewayShareModeLabel(detail.share_mode) }}
              </a-tag>
              <a-tag v-if="detail.enabled === false" color="gray" size="medium">已停用</a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.note || '环境南北向入口；路由只读，切流请到对应泳道的发布会话。' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mdeploy.gateway:manage">
              <template #default="{ disabled }">
                <a-button :disabled="disabled" :loading="probing" @click="probeNow">
                  <template #icon><icon-check-circle /></template>
                  探测
                </a-button>
              </template>
            </PermAction>
            <PermAction code="mdeploy.gateway:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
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
              <a-tab-pane key="overview" title="基础信息">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="登记与连通"
                    subtitle="身份来自环境公共设施；探测 Admin API 不改路由权重。"
                  >
                    <template #actions>
                      <a-button :loading="loading" @click="loadDetail">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="路由"
                        :value="detail.summary?.route_count ?? '-'"
                        highlight
                      >
                        <template #icon><icon-list /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="纳管"
                        :value="detail.summary?.managed_routes ?? '-'"
                      >
                        <template #icon><icon-safe /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="绑定泳道"
                        :value="detail.summary?.bound_lane_count ?? '-'"
                      >
                        <template #icon><icon-branch /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="探测">
                        <a-tag :color="detail.probe?.connected ? 'green' : 'orangered'" size="small">
                          {{ detail.probe?.connected ? '已连通' : '未连通' }}
                        </a-tag>
                        <span class="is-muted">{{ detail.probe?.message || '-' }}</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">接入</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.facility_id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">环境</div>
                          <div class="detail-field-value">
                            <router-link
                              v-if="detail.environment_id"
                              class="primary-link"
                              :to="{
                                name: 'EnvDetail',
                                params: { id: detail.environment_id },
                                query: { tab: 'facilities' },
                              }"
                            >
                              打开环境公共设施
                            </router-link>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">引擎</div>
                          <div class="detail-field-value">{{ gatewayEngineLabel(detail.engine) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">Admin API</div>
                          <div class="detail-field-value">
                            <code>{{ detail.address || '-' }}</code>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">数据面</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.dataplane_url }">
                            {{ detail.dataplane_url || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">指标地址</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.metrics_url }">
                            {{ detail.metrics_url || '未配置（尝试从数据面推断）' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">灰度白名单</div>
                          <div class="detail-field-value">
                            <router-link
                              class="primary-link"
                              :to="{
                                name: route.name,
                                params: route.params,
                                query: { ...route.query, tab: 'admit' },
                              }"
                            >
                              打开灰度白名单
                            </router-link>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">指标</div>
                          <div class="detail-field-value">
                            <router-link
                              class="primary-link"
                              :to="{
                                name: route.name,
                                params: route.params,
                                query: { ...route.query, tab: 'metrics' },
                              }"
                            >
                              打开网关指标
                            </router-link>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Dashboard</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.console_url"
                              :href="detail.console_url"
                              target="_blank"
                              rel="noopener"
                            >
                              打开控制台
                            </a>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">版本</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.version }">
                            {{ detail.version || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近探测</div>
                          <div class="detail-field-value">
                            <template v-if="detail.last_probe_at">
                              <a-tag
                                :color="detail.last_probe_ok ? 'green' : 'orangered'"
                                size="small"
                              >
                                {{ detail.last_probe_ok ? '成功' : '失败' }}
                              </a-tag>
                              <span class="is-muted" style="margin-left: 8px">
                                {{ formatGatewayTime(detail.last_probe_at) }}
                              </span>
                            </template>
                            <span v-else class="is-muted">尚未探测回写</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">健康检查</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.healthcheck_url }"
                          >
                            {{ detail.healthcheck_url || '默认 Admin /routes' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="admit" title="灰度白名单">
                <GatewayAdmitPanel v-if="activeTab === 'admit'" :gateway-id="String(route.params.id || '')" />
              </a-tab-pane>

              <a-tab-pane key="routes" title="路由清单">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="路由表"
                    subtitle="来自 APISIX Admin；未纳管路由只读。改权重请到发布会话。"
                  >
                    <template #actions>
                      <a-button :loading="routesLoading" @click="loadRoutes">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="全部" :value="routes.length" highlight>
                        <template #icon><icon-list /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="纳管" :value="managedRouteCount" />
                      <DetailTabMetricChip label="孤儿" :value="orphanRouteCount" />
                      <DetailTabMetricChip label="DNS 异常" :value="dnsProblemRouteCount" />
                      <DetailTabStatusPanel label="Admin">
                        <a-tag :color="routeProbe?.connected ? 'green' : 'orangered'" size="small">
                          {{ routeProbe?.connected ? '已连通' : '未连通' }}
                        </a-tag>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <a-alert
                    v-if="routeProbe && !routeProbe.connected"
                    type="warning"
                    class="tab-alert"
                  >
                    {{ routeProbe.message || '无法列出路由，请检查 Admin 地址与密钥' }}
                  </a-alert>
                  <a-alert
                    v-else-if="dnsProblemRouteCount > 0"
                    type="warning"
                    class="tab-alert"
                  >
                    {{ dnsProblemRouteCount }} 条路由 Host 与 DNS 对账异常；完整 Zone / 解析请到
                    <router-link class="primary-link" :to="{ name: 'DomainZoneList' }">
                      域名管理
                    </router-link>
                    。
                  </a-alert>
                  <section class="detail-block">
                    <a-table
                      :columns="routeColumns"
                      :data="routes"
                      :pagination="false"
                      :loading="routesLoading"
                      row-key="id"
                      size="small"
                    >
                      <template #hosts="{ record }">
                        {{ (record.hosts || []).join(', ') || '-' }}
                      </template>
                      <template #dns="{ record }">
                        <template v-if="record.dns_status">
                          <a-tooltip :content="routeDnsTooltip(record.dns_status)">
                            <a-tag
                              :color="domainHostCheckColor(record.dns_status.status)"
                              size="small"
                            >
                              {{ domainHostCheckLabel(record.dns_status.status) }}
                            </a-tag>
                          </a-tooltip>
                          <router-link
                            v-if="!isRouteDnsOk(record.dns_status)"
                            class="dns-zone-link"
                            :to="dnsZoneListRoute(record)"
                          >
                            去域名
                          </router-link>
                        </template>
                        <span v-else class="is-muted">-</span>
                      </template>
                      <template #managed="{ record }">
                        <a-tag :color="record.managed ? 'green' : 'gray'" size="small">
                          {{ record.managed ? '纳管' : '未纳管' }}
                        </a-tag>
                        <a-tooltip
                          v-if="record.orphan"
                          content="本环境无对应存活部署单元（或缺少 lane label）；可到 APISIX 手工清理"
                        >
                          <a-tag color="orangered" size="small">孤儿</a-tag>
                        </a-tooltip>
                      </template>
                      <template #lane="{ record }">
                        <router-link
                          v-if="record.lane_id"
                          class="primary-link"
                          :to="laneUnitsRoute(record)"
                        >
                          {{ record.lane_id }}
                        </router-link>
                        <span v-else class="is-muted">-</span>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="upstreams" title="上游节点">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="上游"
                    subtitle="APISIX Upstream 与节点权重（只读）。"
                  >
                    <template #actions>
                      <a-button :loading="upstreamsLoading" @click="loadUpstreams">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="上游" :value="upstreams.length" highlight />
                      <DetailTabMetricChip label="-" value="-" />
                      <DetailTabMetricChip label="-" value="-" />
                      <DetailTabStatusPanel label="Admin">
                        <a-tag :color="upstreamProbe?.connected ? 'green' : 'orangered'" size="small">
                          {{ upstreamProbe?.connected ? '已连通' : '未连通' }}
                        </a-tag>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <section class="detail-block">
                    <a-table
                      :columns="upstreamColumns"
                      :data="upstreams"
                      :pagination="false"
                      :loading="upstreamsLoading"
                      row-key="id"
                      size="small"
                    >
                      <template #nodes="{ record }">
                        <span v-if="record.nodes && Object.keys(record.nodes).length">
                          {{ formatNodes(record.nodes) }}
                        </span>
                        <span v-else class="is-muted">-</span>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="bindings" title="部署绑定">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="部署绑定"
                    subtitle="显式钉了本网关的部署单元，以及唯一公共网关时的默认绑定。"
                  >
                    <template #actions>
                      <a-button :loading="bindingsLoading" @click="loadBindings">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="单元" :value="bindings.length" highlight />
                      <DetailTabMetricChip label="显式" :value="explicitBindingCount" />
                      <DetailTabMetricChip label="-" value="-" />
                      <DetailTabStatusPanel label="说明">
                        <span class="is-muted">切流请到发布会话</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <section class="detail-block">
                    <a-table
                      :columns="bindingColumns"
                      :data="bindings"
                      :pagination="false"
                      :loading="bindingsLoading"
                      row-key="deploy_unit_id"
                      size="small"
                    >
                      <template #name="{ record }">
                        <router-link
                          class="primary-link"
                          :to="{ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } }"
                        >
                          {{ record.name || record.deploy_unit_id }}
                        </router-link>
                      </template>
                      <template #lane="{ record }">
                        <router-link
                          v-if="record.lane_id"
                          class="primary-link"
                          :to="laneUnitsRoute({ lane_id: record.lane_id, service_id: record.service_id })"
                        >
                          {{ record.lane_id }}
                        </router-link>
                        <span v-else class="is-muted">-</span>
                      </template>
                      <template #explicit="{ record }">
                        <a-tag :color="record.explicit ? 'arcoblue' : 'gray'" size="small">
                          {{ record.explicit ? '显式' : '默认公共' }}
                        </a-tag>
                      </template>
                      <template #sessions="{ record }">
                        <router-link
                          v-if="record.lane_id"
                          class="primary-link"
                          :to="laneSessionsRoute(record)"
                        >
                          发布会话
                        </router-link>
                        <span v-else class="is-muted">-</span>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="metrics" title="网关指标">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="网关指标"
                    :subtitle="metrics?.message || '来自 Prometheus 或 APISIX prometheus 插件导出'"
                  >
                    <template #actions>
                      <a-button :loading="metricsLoading" @click="loadMetrics">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        :label="metrics?.summary?.is_rate ? 'QPS' : '请求累计'"
                        :value="metricsRequestDisplay"
                        highlight
                        mono
                      >
                        <template #icon><icon-thunderbolt /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        :label="metrics?.summary?.is_rate ? '4xx/s' : '4xx 累计'"
                        :value="metricsError4Display"
                        mono
                      />
                      <DetailTabMetricChip
                        :label="metrics?.summary?.is_rate ? '5xx/s' : '5xx 累计'"
                        :value="metricsError5Display"
                        mono
                      />
                      <DetailTabStatusPanel label="数据源">
                        <a-tag :color="metrics?.available ? 'green' : 'orangered'" size="small">
                          {{ metrics?.available ? gatewayMetricsSourceLabel(metrics.source) : '不可用' }}
                        </a-tag>
                        <span v-if="metrics?.window" class="is-muted">{{ metrics.window }}</span>
                        <span v-if="metrics?.summary?.error_4xx_ratio != null" class="is-muted">
                          4xx {{ formatGatewayMetricRatio(metrics.summary.error_4xx_ratio) }}
                        </span>
                        <span v-if="metrics?.summary?.error_5xx_ratio != null" class="is-muted">
                          5xx {{ formatGatewayMetricRatio(metrics.summary.error_5xx_ratio) }}
                        </span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <a-alert
                    v-if="metrics && !metrics.available"
                    type="warning"
                    class="tab-alert"
                  >
                    {{ metrics.message || '无法读取指标，请检查 metrics_url 或 APISIX prometheus 插件' }}
                  </a-alert>
                  <section class="detail-block">
                    <h3 class="detail-block-title">按路由 Top</h3>
                    <a-table
                      :columns="metricsRouteColumns"
                      :data="metrics?.routes || []"
                      :pagination="false"
                      :loading="metricsLoading"
                      row-key="route_id"
                      size="small"
                    >
                      <template #traffic="{ record }">
                        {{
                          metrics?.summary?.is_rate
                            ? formatGatewayMetricRate(record.request_rate)
                            : formatGatewayMetricTotal(record.request_total)
                        }}
                      </template>
                      <template #lane="{ record }">
                        <router-link
                          v-if="record.lane_id"
                          class="primary-link"
                          :to="laneUnitsRoute({ lane_id: record.lane_id })"
                        >
                          {{ record.lane_id }}
                        </router-link>
                        <span v-else class="is-muted">-</span>
                      </template>
                      <template #managed="{ record }">
                        <a-tag :color="record.managed ? 'green' : 'gray'" size="small">
                          {{ record.managed ? '纳管' : '未纳管' }}
                        </a-tag>
                      </template>
                    </a-table>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :facility-id="detail.facility_id"
                    show-overview-header
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="网关不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import {
  IconBranch,
  IconCheckCircle,
  IconEdit,
  IconLeft,
  IconList,
  IconRefresh,
  IconSafe,
  IconThunderbolt,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import GatewayAdmitPanel from '@/pages/ops/GatewayAdmitPanel.vue'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { facilityStatusLabel, facilityStatusTagColor } from '@/utils/facility'
import {
  ensureGatewayCatalog,
  formatGatewayMetricRate,
  formatGatewayMetricRatio,
  formatGatewayMetricTotal,
  formatGatewayTime,
  gatewayEngineLabel,
  gatewayMetricsSourceLabel,
  gatewayShareModeColor,
  gatewayShareModeLabel,
} from '@/utils/gateway'
import {
  domainHostCheckColor,
  domainHostCheckLabel,
  ensureDomainCatalog,
  isRouteDnsOk,
} from '@/utils/domain'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'GatewayList' })
const { activeTab } = useTabAnchor(
  ['overview', 'admit', 'routes', 'upstreams', 'bindings', 'metrics', 'events'],
  { defaultTab: 'overview' },
)

const loading = ref(false)
const probing = ref(false)
const detail = ref(null)
const routes = ref([])
const routeProbe = ref(null)
const routesLoading = ref(false)
const routesLoaded = ref(false)
const upstreams = ref([])
const upstreamProbe = ref(null)
const upstreamsLoading = ref(false)
const upstreamsLoaded = ref(false)
const bindings = ref([])
const bindingsLoading = ref(false)
const bindingsLoaded = ref(false)
const metrics = ref(null)
const metricsLoading = ref(false)
const metricsLoaded = ref(false)

const managedRouteCount = computed(() => routes.value.filter((r) => r.managed).length)
const orphanRouteCount = computed(() => routes.value.filter((r) => r.orphan).length)
const dnsProblemRouteCount = computed(
  () => routes.value.filter((r) => r.dns_status && !isRouteDnsOk(r.dns_status)).length,
)
const explicitBindingCount = computed(() => bindings.value.filter((b) => b.explicit).length)
const metricsRequestDisplay = computed(() => {
  const summary = metrics.value?.summary
  if (!summary) return '-'
  return summary.is_rate
    ? formatGatewayMetricRate(summary.request_rate)
    : formatGatewayMetricTotal(summary.request_total)
})
const metricsError4Display = computed(() => {
  const summary = metrics.value?.summary
  if (!summary) return '-'
  return summary.is_rate
    ? formatGatewayMetricRate(summary.error_4xx_rate)
    : formatGatewayMetricTotal(summary.error_4xx_total)
})
const metricsError5Display = computed(() => {
  const summary = metrics.value?.summary
  if (!summary) return '-'
  return summary.is_rate
    ? formatGatewayMetricRate(summary.error_5xx_rate)
    : formatGatewayMetricTotal(summary.error_5xx_total)
})

const routeColumns = [
  { title: 'Host', slotName: 'hosts', width: 180, ellipsis: true },
  { title: 'URI', dataIndex: 'uri', ellipsis: true },
  { title: 'DNS', slotName: 'dns', width: 150 },
  { title: 'Upstream', dataIndex: 'upstream_id', width: 140, ellipsis: true },
  { title: '纳管', slotName: 'managed', width: 140 },
  { title: '泳道', slotName: 'lane', width: 160, ellipsis: true },
  { title: '优先级', dataIndex: 'priority', width: 80 },
]

const upstreamColumns = [
  { title: 'ID', dataIndex: 'id', width: 180, ellipsis: true },
  { title: '名称', dataIndex: 'name', width: 160, ellipsis: true },
  { title: '类型', dataIndex: 'type', width: 100 },
  { title: '节点', slotName: 'nodes' },
]

const bindingColumns = [
  { title: '部署单元', slotName: 'name', width: 180 },
  { title: '泳道', slotName: 'lane', width: 160, ellipsis: true },
  { title: '槽位', dataIndex: 'slot_role', width: 100 },
  { title: '绑定', slotName: 'explicit', width: 110 },
  { title: '切流', slotName: 'sessions', width: 100 },
]

const metricsRouteColumns = [
  { title: 'Route ID', dataIndex: 'route_id', width: 180, ellipsis: true },
  { title: '流量', slotName: 'traffic', width: 140 },
  { title: '泳道', slotName: 'lane', width: 180, ellipsis: true },
  { title: '纳管', slotName: 'managed', width: 100 },
]

const formatNodes = (nodes) =>
  Object.entries(nodes)
    .map(([k, v]) => `${k}=${v}`)
    .join(', ')

const laneUnitsRoute = (record) => {
  const query = { lane_id: record.lane_id }
  if (detail.value?.environment_id) query.environment_id = detail.value.environment_id
  if (record.service_id) query.service_id = record.service_id
  return { name: 'DeployManage', query }
}

const routeDnsTooltip = (dns) => {
  if (!dns) return ''
  const parts = []
  if (dns.message) parts.push(dns.message)
  if (dns.hosts?.length) parts.push(`问题 Host：${dns.hosts.join(', ')}`)
  return parts.join('；') || domainHostCheckLabel(dns.status)
}

const dnsZoneListRoute = (record) => {
  const host = record?.dns_status?.hosts?.[0] || record?.hosts?.[0] || ''
  const query = {}
  if (host) query.keywords = host
  return { name: 'DomainZoneList', query }
}

const laneSessionsRoute = (record) => {
  const query = { lane_id: record.lane_id }
  if (detail.value?.environment_id) query.environment_id = detail.value.environment_id
  if (record.service_id) query.service_id = record.service_id
  return { name: 'ReleaseSessionList', query }
}

const goEdit = () => {
  router.push({ name: 'GatewayEdit', params: { id: route.params.id } })
}

const loadDetail = async () => {
  loading.value = true
  try {
    detail.value = await API.mdeploy.GatewayDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const probeNow = async () => {
  probing.value = true
  try {
    const result = await API.mdeploy.ProbeGatewayById(route.params.id)
    if (result?.connected) Message.success(result.message || '连通正常')
    else Message.error(result?.message || '探测失败')
    await loadDetail()
  } catch (err) {
    Message.error(err?.message || '探测失败')
  } finally {
    probing.value = false
  }
}

const loadRoutes = async () => {
  routesLoading.value = true
  try {
    const resp = await API.mdeploy.GatewayRoutes(route.params.id)
    routes.value = resp?.items || []
    routeProbe.value = resp?.probe || null
    routesLoaded.value = true
  } finally {
    routesLoading.value = false
  }
}

const loadUpstreams = async () => {
  upstreamsLoading.value = true
  try {
    const resp = await API.mdeploy.GatewayUpstreams(route.params.id)
    upstreams.value = resp?.items || []
    upstreamProbe.value = resp?.probe || null
    upstreamsLoaded.value = true
  } finally {
    upstreamsLoading.value = false
  }
}

const loadBindings = async () => {
  bindingsLoading.value = true
  try {
    const resp = await API.mdeploy.GatewayBindings(route.params.id)
    bindings.value = resp?.items || []
    bindingsLoaded.value = true
  } finally {
    bindingsLoading.value = false
  }
}

const loadMetrics = async () => {
  metricsLoading.value = true
  try {
    metrics.value = await API.mdeploy.GatewayMetrics(route.params.id)
    metricsLoaded.value = true
  } finally {
    metricsLoading.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'routes' && !routesLoaded.value) loadRoutes()
  if (tab === 'upstreams' && !upstreamsLoaded.value) loadUpstreams()
  if (tab === 'bindings' && !bindingsLoaded.value) loadBindings()
  if (tab === 'metrics' && !metricsLoaded.value) loadMetrics()
})

onMounted(async () => {
  await Promise.all([ensureGatewayCatalog(), ensureDomainCatalog()])
  await loadDetail()
  if (activeTab.value === 'routes') await loadRoutes()
  if (activeTab.value === 'upstreams') await loadUpstreams()
  if (activeTab.value === 'bindings') await loadBindings()
  if (activeTab.value === 'metrics') await loadMetrics()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}
.tab-alert {
  margin-bottom: 16px;
}
.dns-zone-link {
  margin-left: 6px;
  font-size: 12px;
}
</style>
