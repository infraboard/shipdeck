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
              <h1 class="detail-hero-title">{{ displayTitle }}</h1>
              <a-tag size="medium" :color="releaseProgramStatusColor(detail.status)">
                {{ releaseProgramStatusLabel(detail.status) }}
              </a-tag>
              <a-tag size="medium" color="purple">全链路</a-tag>
              <a-tag size="medium" color="arcoblue">
                {{ releaseSessionTypeLabel(detail.session_type) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc detail-hero-meta">
              <span>{{ environmentLabel(detail.environment_id) }}</span>
              <span class="meta-sep">·</span>
              <span class="meta-with-tip">
                <span class="mono">{{ detail.release_tag }}</span>
                <HelpTip :text="FIELD_TIPS.releaseTag" />
              </span>
              <template v-if="detail.application_release_id">
                <span class="meta-sep">·</span>
                <router-link
                  class="primary-link"
                  :to="{
                    name: 'ApplicationReleaseDetail',
                    params: { id: detail.application_release_id },
                  }"
                >
                  发版单
                </router-link>
              </template>
              <template v-if="hasEntry">
                <span class="meta-sep">·</span>
                <span class="meta-with-tip">
                  入口 {{ entryServiceShort }}
                  <HelpTip :text="FIELD_TIPS.entry" />
                </span>
                <a-tag
                  size="small"
                  :color="gatewayTagColor"
                >
                  {{ gatewayTagLabel }}
                </a-tag>
              </template>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button
              v-if="detail?.pipeline_task_id"
              type="outline"
              @click="goPipelineRun"
            >
              流水线运行
            </a-button>
            <a-button :loading="loading" @click="loadDetail">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <template v-if="isRunning">
              <PermAction v-if="hasEntry" code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-tooltip :content="syncTooltip">
                    <a-button
                      :type="detail?.summary?.entry_gateway_synced ? 'outline' : 'primary'"
                      :disabled="disabled"
                      :loading="acting"
                      @click="doSyncEntryGateway"
                    >
                      {{
                        detail?.summary?.entry_gateway_synced
                          ? '再次同步入口染色'
                          : '同步入口染色'
                      }}
                    </a-button>
                  </a-tooltip>
                </template>
              </PermAction>
              <span v-else class="action-hint">未配置入口成员，办结不要求网关染色</span>
              <PermAction code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-tooltip :content="completeBlockReason || FIELD_TIPS.complete">
                    <span class="btn-wrap">
                      <a-button
                        status="success"
                        :disabled="disabled || Boolean(completeBlockReason)"
                        :loading="acting"
                        @click="() => doComplete(false)"
                      >
                        办结全链路
                      </a-button>
                    </span>
                  </a-tooltip>
                </template>
              </PermAction>
              <PermAction v-if="completeBlockReason" code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-tooltip :content="FIELD_TIPS.forceComplete">
                    <a-button
                      type="outline"
                      status="warning"
                      :disabled="disabled"
                      :loading="acting"
                      @click="doForceComplete"
                    >
                      强制办结
                    </a-button>
                  </a-tooltip>
                </template>
              </PermAction>
              <PermAction code="mdeploy.release:write">
                <template #default="{ disabled }">
                  <a-tooltip content="取消所有进行中的成员发布会话，终止本全链路。">
                    <a-button
                      status="danger"
                      type="outline"
                      :disabled="disabled"
                      :loading="acting"
                      @click="doCancel"
                    >
                      取消
                    </a-button>
                  </a-tooltip>
                </template>
              </PermAction>
            </template>
          </div>
        </section>

        <a-alert
          v-if="nextStepGuide"
          :type="nextStepGuide.alertType || 'info'"
          class="program-next-banner"
          show-icon
        >
          <div class="program-next-banner-body">
            <div class="program-next-banner-kicker">下一步该做什么</div>
            <div class="program-next-banner-title">{{ nextStepGuide.title }}</div>
            <p class="program-next-banner-desc">{{ nextStepGuide.desc }}</p>
            <ol
              v-if="nextStepGuide.steps?.length"
              class="program-next-banner-steps"
            >
              <li v-for="(s, i) in nextStepGuide.steps" :key="i">{{ s }}</li>
            </ol>
            <div v-if="nextStepGuide.cta" class="program-next-banner-actions">
              <PermAction
                v-if="nextStepGuide.cta.needsWrite"
                code="mdeploy.release:write"
                :block-reason="nextStepGuide.cta.blockReason || ''"
              >
                <template #default="{ disabled }">
                  <a-button
                    type="primary"
                    :status="nextStepGuide.cta.status"
                    :disabled="disabled"
                    :loading="acting"
                    @click="runNextStepCta"
                  >
                    {{ nextStepGuide.cta.label }}
                  </a-button>
                </template>
              </PermAction>
              <a-button
                v-else
                type="primary"
                @click="runNextStepCta"
              >
                {{ nextStepGuide.cta.label }}
              </a-button>
              <span
                v-if="nextStepGuide.cta.blockReason"
                class="program-next-banner-block"
              >
                {{ nextStepGuide.cta.blockReason }}
              </span>
            </div>
          </div>
        </a-alert>

        <div class="detail-body">
          <div class="detail-blocks">
            <section class="detail-block page-panel">
              <DetailTabOverviewShell
                title="进度概览"
                subtitle="多服务共用发布标记，各自在发布会话里部署 / 切流 / 验证；全部就绪后再办结。"
              >
                <template #actions>
                  <a-button size="small" :loading="loading" @click="loadDetail">
                    <template #icon><icon-refresh /></template>
                    刷新
                  </a-button>
                </template>
                <template #metrics>
                  <DetailTabMetricChip
                    label="成员"
                    :value="detail.summary?.total_members || 0"
                    highlight
                  />
                  <DetailTabMetricChip
                    label="进行中"
                    :value="detail.summary?.active_members || 0"
                  />
                  <DetailTabMetricChip
                    label="已验证"
                    :value="detail.summary?.verified_members || 0"
                  />
                  <DetailTabStatusPanel label="办结门禁">
                    <template v-if="isRunning">
                      <a-tag
                        v-if="completeBlockReason"
                        size="small"
                        color="orangered"
                      >
                        暂不可办结
                      </a-tag>
                      <a-tag v-else size="small" color="green">可办结</a-tag>
                      <span v-if="hasEntry" class="status-extra">
                        入口染色
                        <HelpTip :text="FIELD_TIPS.gatewayDye" />
                        ：{{ detail.summary?.entry_gateway_synced ? '已注入' : '未同步' }}
                      </span>
                    </template>
                    <template v-else>
                      <a-tag
                        size="small"
                        :color="releaseProgramStatusColor(detail.status)"
                      >
                        {{ releaseProgramStatusLabel(detail.status) }}
                      </a-tag>
                      <span v-if="hasEntry" class="status-extra muted">
                        办结后入口染色会清理，属正常
                      </span>
                    </template>
                  </DetailTabStatusPanel>
                </template>
              </DetailTabOverviewShell>
              <a-alert
                v-if="isRunning && completeBlockReason"
                type="warning"
                class="gate-alert"
                show-icon
              >
                {{ completeBlockReason }}
              </a-alert>
            </section>

            <section class="detail-block page-panel member-matrix-anchor">
              <div class="detail-block-head">
                <div class="detail-block-title-row">
                  <h3 class="detail-block-title">成员矩阵</h3>
                  <HelpTip :text="FIELD_TIPS.matrix" />
                </div>
                <p class="detail-block-sub">
                  每个成员对应一个发布会话。按行查看建议下一步；点「看会话」进入部署 / 切流 / 验证。
                  顺序 &gt; 0 为软约束（仅提示，不硬拦）。
                </p>
              </div>
              <a-table
                :data="sortedMembers"
                :pagination="false"
                size="small"
                row-key="session_id"
              >
                <template #columns>
                  <a-table-column title="顺序" :width="64">
                    <template #cell="{ record }">
                      {{ record.order || 0 }}
                    </template>
                  </a-table-column>
                  <a-table-column :width="100">
                    <template #title>
                      <span class="th-with-tip">
                        阶段
                        <HelpTip :text="FIELD_TIPS.phase" />
                      </span>
                    </template>
                    <template #cell="{ record }">
                      {{ releaseProgramPhaseLabel(record.phase) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="服务">
                    <template #cell="{ record }">
                      <div class="svc-cell">
                        <span>{{ serviceLabel(record.service_id) }}</span>
                        <a-tag v-if="isEntryMember(record)" size="small" color="purple">
                          入口
                        </a-tag>
                      </div>
                    </template>
                  </a-table-column>
                  <a-table-column :width="140">
                    <template #title>
                      <span class="th-with-tip">
                        泳道
                        <HelpTip :text="FIELD_TIPS.lane" />
                      </span>
                    </template>
                    <template #cell="{ record }">
                      <span class="mono muted">{{ shortId(record.lane_id) }}</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="状态" :width="100">
                    <template #cell="{ record }">
                      <a-tag
                        size="small"
                        :color="releaseProgramMemberStatusColor(record.member_status)"
                      >
                        {{ releaseProgramMemberStatusLabel(record.member_status) }}
                      </a-tag>
                    </template>
                  </a-table-column>
                  <a-table-column title="验证" :width="72">
                    <template #cell="{ record }">
                      <a-tag size="small" :color="record.verified ? 'green' : 'gold'">
                        {{ record.verified ? '已验证' : '未验证' }}
                      </a-tag>
                    </template>
                  </a-table-column>
                  <a-table-column :width="100">
                    <template #title>
                      <span class="th-with-tip">
                        网关染色
                        <HelpTip :text="FIELD_TIPS.gatewayDye" />
                      </span>
                    </template>
                    <template #cell="{ record }">
                      <template v-if="isEntryMember(record)">
                        <a-tag
                          v-if="isRunning"
                          size="small"
                          :color="record.gateway_tag_synced ? 'green' : 'orangered'"
                        >
                          {{ record.gateway_tag_synced ? '已注入' : '未同步' }}
                        </a-tag>
                        <span v-else class="muted">办结后清理</span>
                      </template>
                      <span v-else class="muted">—</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="建议下一步" :ellipsis="true" :width="200">
                    <template #cell="{ record }">
                      <span :class="{ 'is-hint-warn': record.order_blocked }">
                        {{ record.next_hint || '—' }}
                      </span>
                    </template>
                  </a-table-column>
                  <a-table-column title="操作" :width="100" align="center">
                    <template #cell="{ record }">
                      <template v-if="record.session_id">
                        <a-tooltip
                          v-if="record.order_blocked"
                          :content="record.order_block_reason || '顺序未就绪（软约束，仍可进会话）'"
                        >
                          <router-link
                            class="primary-link"
                            :to="{
                              name: 'ReleaseSessionDetail',
                              params: { id: record.session_id },
                            }"
                          >
                            看会话
                          </router-link>
                        </a-tooltip>
                        <router-link
                          v-else
                          class="primary-link"
                          :to="{
                            name: 'ReleaseSessionDetail',
                            params: { id: record.session_id },
                          }"
                        >
                          看会话
                        </router-link>
                      </template>
                      <span v-else class="muted">—</span>
                    </template>
                  </a-table-column>
                </template>
              </a-table>
              <p v-if="humanRemark" class="remark-text">备注：{{ humanRemark }}</p>
            </section>

            <section v-if="hasRelatedLinks" class="detail-block page-panel">
              <h3 class="detail-block-title">关联与溯源</h3>
              <div class="detail-fields">
                <div v-if="detail.application_release_id" class="detail-field">
                  <div class="detail-field-label">
                    应用发版单
                    <HelpTip text="本全链路从哪张发版单打开；可回发版单继续环境推进。" />
                  </div>
                  <div class="detail-field-value">
                    <router-link
                      class="primary-link"
                      :to="{
                        name: 'ApplicationReleaseDetail',
                        params: { id: detail.application_release_id },
                      }"
                    >
                      {{ shortId(detail.application_release_id) }}
                    </router-link>
                  </div>
                </div>
                <div v-if="detail.pipeline_task_id" class="detail-field">
                  <div class="detail-field-label">流水线运行</div>
                  <div class="detail-field-value">
                    <a class="primary-link" href="javascript:;" @click.prevent="goPipelineRun">
                      {{ shortId(detail.pipeline_task_id) }}
                    </a>
                  </div>
                </div>
                <div v-if="detail.task_id" class="detail-field">
                  <div class="detail-field-label">流水线步骤任务</div>
                  <div class="detail-field-value">
                    <a class="primary-link" href="javascript:;" @click.prevent="goSessionTask">
                      {{ shortId(detail.task_id) }}
                    </a>
                  </div>
                </div>
                <div v-if="detail.blueprint_run_id" class="detail-field">
                  <div class="detail-field-label">Blueprint Run</div>
                  <div class="detail-field-value mono">
                    {{ shortId(detail.blueprint_run_id) }}
                  </div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">全链路 ID</div>
                  <div class="detail-field-value mono">{{ detail.id }}</div>
                </div>
              </div>
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="全链路发布不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="confirmVisible"
      :title="confirmTitle"
      :ok-loading="acting"
      unmount-on-close
      @before-ok="onConfirmBeforeOk"
    >
      <p class="confirm-modal-body">{{ confirmContent }}</p>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import HelpTip from '@/components/HelpTip.vue'
import PermAction from '@/components/PermAction.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { ensureReleaseSessionCatalog, releaseSessionTypeLabel } from '@/utils/releaseSession'
import {
  ensureReleaseProgramCatalog,
  releaseProgramMemberStatusColor,
  releaseProgramMemberStatusLabel,
  releaseProgramPhaseLabel,
  releaseProgramStatusColor,
  releaseProgramStatusLabel,
} from '@/utils/releaseProgram'
import { shortDeployId as shortId } from '@/utils/serviceDeploy'

const FIELD_TIPS = {
  releaseTag:
    '全链路共享的发布标记。各成员会话与入口网关染色都钉在这个 tag 上，用来把流量打到本次旁路。',
  entry:
    '入口服务：流量先进来的那个。办结前要对它的网关路由注入发布标记（同步入口染色）。',
  gatewayDye:
    '网关染色 = 在 APISIX 入口路由写入 x-release-tag。用户带对应标记才会打到本次全链路旁路。办结后会清理。',
  matrix:
    '成员矩阵：一行一个服务/泳道。真正的部署与切流在「发布会话」里完成；本页负责看齐进度并办结。',
  phase: '链路阶段角色，如入口 / 核心。来自创建时的成员配置，便于识别依赖。',
  lane: '泳道：同一服务旁路实例的隔离标识。全链路要求相关成员落在约定泳道。',
  complete: '全部成员验证通过，且（若有入口）已同步网关染色后，可办结并清理染色。',
  forceComplete: '跳过未验证 / 未染色门禁强制办结，仅作运维兜底，请确认风险。',
}

const route = useRoute()
const router = useRouter()
const programId = computed(() => route.params.id)
const loading = ref(false)
const acting = ref(false)
const detail = ref(null)
const envNameMap = ref(new Map())
const serviceNameMap = ref(new Map())
const confirmVisible = ref(false)
const confirmTitle = ref('')
const confirmContent = ref('')
/** @type {import('vue').Ref<null | (() => Promise<void>)>} */
const confirmAction = ref(null)

const { goBack } = useFootprintBack({ name: 'ReleaseProgramList' })
const isRunning = computed(() => detail.value?.status === 'running')
const hasRelatedLinks = computed(
  () =>
    Boolean(
      detail.value?.application_release_id ||
        detail.value?.task_id ||
        detail.value?.pipeline_task_id ||
        detail.value?.blueprint_run_id ||
        detail.value?.id,
    ),
)
const completeBlockReason = computed(() =>
  isRunning.value ? detail.value?.summary?.complete_block_reason || '' : '',
)
const hasEntry = computed(
  () => Boolean(detail.value?.entry_service_id && detail.value?.entry_lane_id),
)
const sortedMembers = computed(() =>
  [...(detail.value?.members || [])].sort((a, b) => {
    const oa = Number(a.order) || 0
    const ob = Number(b.order) || 0
    if (oa !== ob) return oa - ob
    return String(a.service_id).localeCompare(String(b.service_id))
  }),
)

/** 名称常为「发版单名/uuid」，标题只展示可读前缀。 */
const displayTitle = computed(() => {
  const raw = (detail.value?.name || '').trim()
  if (!raw) return shortId(detail.value?.id) || '全链路发布'
  const slash = raw.indexOf('/')
  if (slash > 0) {
    const head = raw.slice(0, slash).trim()
    const tail = raw.slice(slash + 1).trim()
    if (head && /^[0-9a-f-]{8,}$/i.test(tail)) return head
  }
  return raw
})

const humanRemark = computed(() => {
  const r = (detail.value?.remark || '').trim()
  if (!r) return ''
  // 系统写入的溯源串不在备注区重复展示（已在「关联与溯源」）
  if (/^application_release=/.test(r) || /stage=/.test(r)) return ''
  return r
})

const entryServiceShort = computed(() => {
  if (!hasEntry.value) return ''
  return serviceLabel(detail.value.entry_service_id)
})

const gatewayTagLabel = computed(() => {
  if (!hasEntry.value) return ''
  if (!isRunning.value) return '办结后已清理'
  return detail.value?.summary?.entry_gateway_synced ? '网关已染色' : '网关未染色'
})

const gatewayTagColor = computed(() => {
  if (!isRunning.value) return 'gray'
  return detail.value?.summary?.entry_gateway_synced ? 'green' : 'orangered'
})

const syncTooltip = computed(() =>
  detail.value?.summary?.entry_gateway_synced
    ? '可再次同步，覆盖入口路由上的发布标记'
    : '对入口成员网关注入发布标记（x-release-tag），办结前通常需要这一步',
)

const nextStepGuide = computed(() => {
  const d = detail.value
  if (!d) return null
  if (d.status === 'completed') {
    return {
      alertType: 'success',
      title: '本全链路已办结',
      desc: '成员会话已结束，入口染色通常已清理。可回发版单继续下一环境，或回看各成员会话记录。',
      steps: [],
      cta: d.application_release_id
        ? { kind: 'release', label: '回发版单' }
        : { kind: 'list', label: '返回全链路列表' },
    }
  }
  if (d.status === 'cancelled') {
    return {
      alertType: 'warning',
      title: '本全链路已取消',
      desc: '进行中的成员会话已取消。如需再发，请从发版单重新开执行。',
      steps: [],
      cta: d.application_release_id
        ? { kind: 'release', label: '回发版单' }
        : null,
    }
  }
  if (d.status === 'failed') {
    return {
      alertType: 'error',
      title: '全链路失败',
      desc: '请打开失败成员的发布会话查看原因；必要时强制办结或取消后重开。',
      steps: ['在成员矩阵找到失败行', '点「看会话」排查', '处理完后刷新本页'],
      cta: null,
    }
  }
  if (d.status !== 'running') return null

  const members = d.members || []
  const unverified = members.filter(
    (m) => m.member_status !== 'cancelled' && !m.verified,
  )
  if (unverified.length) {
    const first = unverified[0]
    return {
      title: '推进各成员发布会话',
      desc: `还有 ${unverified.length} 个成员未验证。请进入对应发布会话完成部署、切流与验证。`,
      steps: [
        '在下方成员矩阵点「看会话」',
        '在会话内：部署 → 切流 → 验证',
        '全部验证后回到本页办结',
      ],
      cta: first?.session_id
        ? {
            kind: 'session',
            label: `看会话 · ${serviceLabel(first.service_id)}`,
            sessionId: first.session_id,
          }
        : { kind: 'focus_matrix', label: '查看成员矩阵' },
    }
  }
  if (hasEntry.value && !d.summary?.entry_gateway_synced) {
    return {
      title: '同步入口网关染色',
      desc: '成员都已验证。办结前请给入口服务网关写入本次发布标记，否则带标流量进不了旁路。',
      steps: [
        '点「同步入口染色」',
        '确认入口染色状态变为已注入',
        '再点「办结全链路」',
      ],
      cta: {
        kind: 'sync',
        label: '同步入口染色',
        needsWrite: true,
      },
    }
  }
  return {
    title: '办结全链路',
    desc: '成员已验证且门禁通过。办结会结束成员会话并清理入口染色。',
    steps: ['确认矩阵无异常', '点「办结全链路」'],
    cta: {
      kind: 'complete',
      label: '办结全链路',
      needsWrite: true,
      blockReason: completeBlockReason.value,
      status: 'success',
    },
  }
})

const environmentLabel = (id) => envNameMap.value.get(id) || id
const serviceLabel = (id) => serviceNameMap.value.get(id) || shortId(id)
const isEntryMember = (record) =>
  record?.service_id === detail.value?.entry_service_id &&
  record?.lane_id === detail.value?.entry_lane_id

const runNextStepCta = () => {
  const cta = nextStepGuide.value?.cta
  if (!cta) return
  switch (cta.kind) {
    case 'sync':
      return doSyncEntryGateway()
    case 'complete':
      return doComplete(false)
    case 'session':
      return router.push({
        name: 'ReleaseSessionDetail',
        params: { id: cta.sessionId },
      })
    case 'release':
      return router.push({
        name: 'ApplicationReleaseDetail',
        params: { id: detail.value.application_release_id },
      })
    case 'list':
      return router.push({ name: 'ReleaseProgramList' })
    case 'focus_matrix': {
      document.querySelector('.member-matrix-anchor')?.scrollIntoView({
        behavior: 'smooth',
        block: 'start',
      })
      return undefined
    }
    default:
      return undefined
  }
}

const loadNameMaps = async () => {
  try {
    const envResp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    const envMap = new Map()
    for (const item of envResp?.items || []) {
      envMap.set(item.id, item.display_name || item.name || item.id)
    }
    envNameMap.value = envMap
  } catch {
    /* ignore */
  }
  try {
    const appResp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    const svcMap = new Map()
    await Promise.all(
      (appResp?.items || []).map(async (app) => {
        const svcResp = await API.flow.AppServiceList(app.id, { page_size: 500, page_number: 1 })
        for (const svc of svcResp?.items || []) {
          svcMap.set(svc.id, svc.display_name || svc.name || svc.id)
        }
      }),
    )
    serviceNameMap.value = svcMap
  } catch {
    /* ignore */
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    detail.value = await API.mdeploy.ReleaseProgramDetail(programId.value)
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const openConfirm = (title, content, action) => {
  confirmTitle.value = title
  confirmContent.value = content
  confirmAction.value = action
  confirmVisible.value = true
}

const onConfirmBeforeOk = async () => {
  acting.value = true
  try {
    await confirmAction.value?.()
    return true
  } catch (e) {
    Message.error(e?.message || '操作失败')
    return false
  } finally {
    acting.value = false
  }
}

const doSyncEntryGateway = () => {
  openConfirm(
    '同步入口网关染色',
    `将对入口服务「${entryServiceShort.value}」的网关路由写入发布标记 ${detail.value?.release_tag || ''}。`,
    async () => {
      detail.value = await API.mdeploy.ReleaseProgramSyncEntryGateway(programId.value, {})
      Message.success('入口染色已同步')
    },
  )
}

const goPipelineRun = () => {
  const id = detail.value?.pipeline_task_id
  if (!id) return
  router.push({ name: 'PipelineTaskDetail', params: { id } })
}

const goSessionTask = () => {
  const id = detail.value?.task_id
  if (!id) return
  router.push({ name: 'TaskDetail', params: { id } })
}

const doComplete = (force = false) => {
  openConfirm(
    force ? '强制办结全链路' : '办结全链路',
    force
      ? '将跳过「成员未验证 / 入口未染色」门禁，依次办结成员发布会话。请确认风险。'
      : '将依次办结成员发布会话，并清理入口网关染色。',
    async () => {
      detail.value = await API.mdeploy.ReleaseProgramComplete(
        programId.value,
        force ? { force: true } : {},
      )
      Message.success(force ? '已强制办结' : '已办结')
    },
  )
}

const doForceComplete = () => doComplete(true)

const doCancel = () => {
  openConfirm(
    '取消全链路发布',
    '将取消所有进行中的成员发布会话。',
    async () => {
      detail.value = await API.mdeploy.ReleaseProgramCancel(programId.value, {})
      Message.success('已取消')
    },
  )
}

onMounted(async () => {
  await Promise.all([ensureReleaseProgramCatalog(), ensureReleaseSessionCatalog(), loadNameMaps()])
  await loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.meta-sep {
  margin: 0 6px;
  color: var(--color-text-4);
}

.meta-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.muted {
  color: var(--color-text-3);
}

.remark-text {
  margin: 12px 0 0;
  color: var(--color-text-3);
  font-size: 13px;
}

.action-hint {
  color: var(--color-text-3);
  font-size: 12px;
  max-width: 220px;
  line-height: 1.4;
}

.confirm-modal-body {
  margin: 0;
  color: var(--color-text-2);
  line-height: 1.6;
}

.btn-wrap {
  display: inline-flex;
}

.program-next-banner {
  margin: 0 0 16px;
  border-radius: 0;
}

.program-next-banner :deep(.arco-alert-body) {
  flex: 1;
  min-width: 0;
}

.program-next-banner-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.program-next-banner-kicker {
  font-size: 12px;
  color: var(--color-text-3);
}

.program-next-banner-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}

.program-next-banner-desc {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.55;
}

.program-next-banner-steps {
  margin: 2px 0 0;
  padding-left: 18px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.55;
}

.program-next-banner-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 6px;
}

.program-next-banner-block {
  font-size: 12px;
  color: rgb(var(--warning-6));
}

.detail-block-head {
  margin-bottom: 12px;
}

.detail-block-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.detail-block-head .detail-block-title {
  margin: 0;
}

.detail-block-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.gate-alert {
  margin-top: 12px;
  border-radius: 0;
}

.status-extra {
  font-size: 12px;
  color: var(--color-text-2);
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.th-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.svc-cell {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.is-hint-warn {
  color: rgb(var(--orange-6));
}

.detail-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 16px;
}

.detail-field.is-full {
  grid-column: 1 / -1;
}

.detail-field-label {
  color: var(--color-text-3);
  font-size: 12px;
  margin-bottom: 4px;
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.detail-field-value {
  color: var(--color-text-1);
  font-size: 13px;
}
</style>
