<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ unit?.name || '回滚到某版' }}</h1>
            <a-tag size="medium">回滚到某版</a-tag>
            <a-tag v-if="plan?.drift" size="small" color="orangered">漂移</a-tag>
          </div>
          <p class="detail-hero-desc">
            把这个单元从现在线上回到某一个曾经成功落地的版本。不是再发一版，也不是只切流量。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
            <span class="disabled-btn-wrap">
              <a-button type="primary" disabled>回滚到此版</a-button>
            </span>
          </a-tooltip>
          <a-button
            v-else
            type="primary"
            :loading="submitting"
            @click="confirmRollback"
          >
            回滚到此版
          </a-button>
        </div>
      </section>

      <div class="detail-body">
        <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
        <ExecutionApprovalHold
          :hold="approvalHold.visible"
          :executing="approvalHold.executing"
          :abandoning="approvalHold.abandoning"
          :refreshing="approvalHold.refreshing"
          @execute="approvalHold.execute"
          @abandon="approvalHold.abandon"
          @open="approvalHold.openApproval"
          @refresh="approvalHold.refreshNow"
          @dismiss="approvalHold.dismiss"
        />
        <a-alert
          v-if="plan?.drift"
          type="warning"
          class="rb-alert"
        >
          线上与最近成功记录不一致。回滚仍可进行，请核对 digest。
        </a-alert>
        <a-alert
          v-if="plan?.suggested_session_id"
          type="info"
          class="rb-alert"
        >
          {{ plan.suggested_session_hint || '本场办结回基线请到发布会话' }}
          <a class="primary-link" href="#" @click.prevent="goSession(plan.suggested_session_id)">
            去会话回滚
          </a>
        </a-alert>
        <a-alert v-if="plan?.plan?.length" type="info" class="rb-alert">
          <ul class="rb-plan">
            <li v-for="(line, idx) in plan.plan" :key="idx">{{ line }}</li>
          </ul>
        </a-alert>

        <div class="detail-blocks">
          <div class="rb-compare">
            <section class="detail-block rb-compare-card">
              <h3 class="detail-block-title">当前线上</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">环境 / 形态</div>
                  <div class="detail-field-value">
                    {{ plan?.current?.environment_name || '-' }}
                    ·
                    {{ plan?.current?.platform || '-' }}/{{ plan?.current?.kind || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">槽 / 承接</div>
                  <div class="detail-field-value">
                    {{ sideText(plan?.current) }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">制品</div>
                  <div class="detail-field-value is-mono">{{ artifactText(plan?.current) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">配置发布号</div>
                  <div class="detail-field-value">{{ plan?.current?.config_release_no || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">副本就绪</div>
                  <div class="detail-field-value is-nums">
                    {{ readyText(plan?.current) }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">最近成功记录</div>
                  <div class="detail-field-value">
                    {{ plan?.current?.create_by || '-' }}
                    ·
                    {{ formatDeployTime(plan?.current?.create_at) }}
                  </div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">发版单 / 会话</div>
                  <div class="detail-field-value">
                    <a-space wrap>
                      <a
                        v-if="plan?.current?.application_release_id"
                        class="primary-link"
                        href="javascript:;"
                        @click.prevent="goRelease(plan.current.application_release_id)"
                      >
                        发版单
                      </a>
                      <a
                        v-if="plan?.current?.release_session_id"
                        class="primary-link"
                        href="javascript:;"
                        @click.prevent="goSession(plan.current.release_session_id)"
                      >
                        发布会话
                      </a>
                      <span
                        v-if="!plan?.current?.application_release_id && !plan?.current?.release_session_id"
                        class="is-muted"
                      >
                        —
                      </span>
                    </a-space>
                  </div>
                </div>
              </div>
            </section>

            <section class="detail-block rb-compare-card">
              <h3 class="detail-block-title">目标版本</h3>
              <div v-if="plan?.target" class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">环境 / 形态</div>
                  <div class="detail-field-value">
                    {{ plan.target.environment_name || '-' }}
                    ·
                    {{ plan.target.platform || '-' }}/{{ plan.target.kind || '-' }}
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">制品</div>
                  <div class="detail-field-value is-mono">{{ artifactText(plan.target) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">配置发布号</div>
                  <div class="detail-field-value">{{ plan.target.config_release_no || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">Diff</div>
                  <div class="detail-field-value">
                    <a-space wrap>
                      <a-tag v-if="plan.diff?.artifact" size="small" color="orangered">制品</a-tag>
                      <a-tag v-if="plan.diff?.digest" size="small" color="orangered">digest</a-tag>
                      <a-tag v-if="plan.diff?.config" size="small" color="orangered">配置</a-tag>
                      <span
                        v-if="!plan.diff?.artifact && !plan.diff?.digest && !plan.diff?.config"
                        class="is-muted"
                      >
                        无 Diff
                      </span>
                    </a-space>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">当时操作人</div>
                  <div class="detail-field-value">{{ plan.target.create_by || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">来源</div>
                  <div class="detail-field-value">
                    <a-space wrap>
                      <a-tag v-if="selectedIsBaseline" size="small" color="arcoblue">发版基线</a-tag>
                      <span>
                        {{ plan.target.from_rollback ? '该版本由回滚落地' : '升级成功' }}
                      </span>
                    </a-space>
                  </div>
                </div>
              </div>
              <p v-else class="is-muted">请在下方选择一条成功记录</p>
            </section>
          </div>

          <section class="detail-block">
            <h3 class="detail-block-title">选择要回到的版本</h3>
            <a-table
              :columns="columns"
              :data="plan?.candidates || []"
              :pagination="false"
              row-key="service_deploy_id"
              size="small"
              :row-class="rowClass"
              @row-click="onPick"
            >
              <template #status="{ record }">
                <a-tag size="small" :color="deployStatusColor(record.status)">
                  {{ deployStatusLabel(record.status) }}
                </a-tag>
              </template>
              <template #artifact="{ record }">
                <span class="is-mono">{{ record.artifact_tag || '-' }}</span>
                <span v-if="record.artifact_digest" class="is-muted">
                  · {{ shortDigest(record.artifact_digest) }}
                </span>
                <a-tag v-if="record.from_rollback" size="small" color="orangered">回滚落地</a-tag>
                <a-tag v-if="record.is_release_baseline" size="small" color="arcoblue">发版基线</a-tag>
                <a-tag v-if="record.is_current" size="small">当前</a-tag>
              </template>
              <template #time="{ record }">
                <span class="is-nums">{{ formatDeployTime(record.create_at) }}</span>
              </template>
              <template #pick="{ record }">
                <a-tooltip v-if="!record.selectable" :content="record.reason || '不能选这一条'">
                  <span class="disabled-btn-wrap">
                    <a-button type="text" size="small" disabled>
                      {{ record.is_current ? '当前' : '选用' }}
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button
                  v-else
                  type="text"
                  size="small"
                  @click.stop="onPick(record)"
                >
                  {{ record.service_deploy_id === selectedId ? '已选' : '选用' }}
                </a-button>
              </template>
              <template #empty>
                <a-empty description="还没有成功落地的版本" />
              </template>
            </a-table>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">回滚原因</h3>
            <a-textarea
              v-model="reason"
              :max-length="512"
              show-word-limit
              aria-label="回滚原因"
              placeholder="必填，写入审计"
            />
          </section>
        </div>

        <p v-if="plan?.application_release_id && !plan?.diff?.artifact && !plan?.diff?.digest && !plan?.diff?.config">
          <a class="primary-link" href="javascript:;" @click.prevent="goRemediation">
            去发版单恢复切流
          </a>
        </p>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ExecutionApprovalHold from '@/components/ExecutionApprovalHold.vue'
import { useExecutionApprovalHold } from '@/composables/useExecutionApprovalHold'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useAuthzStore } from '@/stores/authz'
import { hasPerm, permDenyReason } from '@/utils/perm'
import { applicationReleaseRemediationRoute } from '@/utils/applicationRelease'
import {
  deployStatusColor,
  deployStatusLabel,
  ensureServiceDeployCatalog,
  formatDeployTime,
} from '@/utils/serviceDeploy'

const route = useRoute()
const router = useRouter()
const authz = useAuthzStore()
const unitId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({ name: 'DeployUnitDetail', params: { id: route.params.id } })

const approvalHold = useExecutionApprovalHold({
  scopeKey: () => `deploy-unit-rollback:${unitId.value}`,
  onExecuted: async () => {
    router.push({
      name: 'DeployUnitDetail',
      params: { id: unitId.value },
      query: { tab: 'deploys' },
    })
  },
})

const loading = ref(false)
const submitting = ref(false)
const unit = ref(null)
const plan = ref(null)
const reason = ref('')
const selectedId = ref('')

const columns = [
  { title: '状态', slotName: 'status', width: 120 },
  { title: '制品', slotName: 'artifact' },
  { title: '配置', dataIndex: 'config_release_no', width: 100 },
  { title: '操作人', dataIndex: 'create_by', width: 120 },
  { title: '时间', slotName: 'time', width: 168 },
  { title: '', slotName: 'pick', width: 80 },
]

const artifactText = (side) => {
  if (!side) return '-'
  const tag = side.artifact_tag || '-'
  const dig = shortDigest(side.artifact_digest || side.observe_digest)
  return dig ? `${tag} · ${dig}` : tag
}

const shortDigest = (d) => {
  const s = String(d || '').trim()
  if (!s) return ''
  return s.length > 19 ? `${s.slice(0, 19)}…` : s
}

const sideText = (side) => {
  if (!side) return '-'
  const slot = side.slot_role || '-'
  const serve = side.is_serving ? '承接' : '未承接'
  const peer = side.peer_name ? ` · 对端 ${side.peer_name}` : ''
  return `${slot} · ${serve}${peer}`
}

const readyText = (side) => {
  if (!side) return '-'
  const ready = Number(side.ready_count)
  const desired = Number(side.desired_count)
  if (!Number.isFinite(ready) && !Number.isFinite(desired)) return '-'
  return `${Number.isFinite(ready) ? ready : 0} / ${Number.isFinite(desired) ? desired : 0}`
}

const rowClass = (record) => {
  if (record?.service_deploy_id && record.service_deploy_id === selectedId.value) {
    return 'rb-row-selected'
  }
  return ''
}

const submitBlockReason = computed(() => {
  const held = approvalHold.blockReason('rollback')
  if (held) return held
  if (!authz.loaded) return '正在确认权限…'
  if (!hasPerm('mdeploy.deploy:rollback')) {
    return permDenyReason('mdeploy.deploy:rollback') || '没有回滚权限'
  }
  if (!reason.value.trim()) return '请填写回滚原因'
  const blockers = plan.value?.blockers || []
  if (blockers.length) return blockers[0].reason
  if (!plan.value?.can_execute) return '当前不能回滚'
  if (!selectedId.value) return '请选择要回到的版本'
  return ''
})

const selectedIsBaseline = computed(() => {
  const id = selectedId.value
  if (!id) return false
  return (plan.value?.candidates || []).some(
    (c) => c?.service_deploy_id === id && c?.is_release_baseline,
  )
})

const goRelease = (id) => {
  if (!id) return
  router.push({ name: 'ApplicationReleaseDetail', params: { id } })
}

const goSession = (id) => {
  if (!id) return
  router.push({ name: 'ReleaseSessionDetail', params: { id } })
}

const load = async () => {
  loading.value = true
  try {
    const params = {}
    if (selectedId.value) params.to_service_deploy_id = selectedId.value
    else if (route.query.to) params.to_service_deploy_id = String(route.query.to)
    else if (route.query.focus === 'previous') params.focus = 'previous'
    const [u, p] = await Promise.all([
      API.mdeploy.DeployUnitDetail(unitId.value),
      API.mdeploy.DeployUnitRollbackPlan(unitId.value, params),
    ])
    unit.value = u
    plan.value = p
    if (!selectedId.value && p?.target?.service_deploy_id) {
      selectedId.value = p.target.service_deploy_id
    }
    // R18：预选后写进 ?to=（含 focus=previous），刷新可恢复
    if (
      selectedId.value &&
      String(route.query.to || '') !== selectedId.value
    ) {
      router.replace({
        name: 'DeployUnitRollback',
        params: { id: unitId.value },
        query: { to: selectedId.value },
      })
    }
  } catch (e) {
    Message.error(e?.message || '加载回滚计划失败')
  } finally {
    loading.value = false
  }
}

const onPick = (record) => {
  if (!record?.selectable) return
  const id = String(record.service_deploy_id || '').trim()
  if (!id) return
  selectedId.value = id
  router.replace({
    name: 'DeployUnitRollback',
    params: { id: unitId.value },
    query: { to: id },
  })
}

const confirmRollback = () => {
  const target = plan.value?.target
  const current = plan.value?.current
  const drift = plan.value?.drift
    ? '线上与最近成功记录不一致。'
    : ''
  Modal.confirm({
    title: '确认回滚到此版',
    content: `${drift}将把制品从 ${artifactText(current)} 换为 ${artifactText(target)}。`,
    okText: '回滚到此版',
    onOk: submit,
  })
}

const submit = async () => {
  submitting.value = true
  const body = {
    to_service_deploy_id: selectedId.value,
    reason: reason.value.trim(),
  }
  try {
    await API.mdeploy.RollbackDeployUnit(unitId.value, body, { skipErrorMessage: true })
    Message.success('已发起回滚')
    router.push({ name: 'DeployUnitDetail', params: { id: unitId.value }, query: { tab: 'deploys' } })
  } catch (e) {
    if (
      approvalHold.capture(e, {
        method: 'POST',
        url: `/api/devops-server/v1/deploy_unit/${unitId.value}/rollback`,
        body,
        label: '回滚到某版',
        actionKey: 'rollback',
      })
    ) {
      return
    }
    Message.error(e?.message || '回滚失败')
  } finally {
    submitting.value = false
  }
}

const goRemediation = () => {
  const id = plan.value?.application_release_id
  if (!id) return
  router.push(applicationReleaseRemediationRoute(id))
}

watch(
  () => [route.query.to, route.query.focus],
  () => {
    if (route.query.to) selectedId.value = String(route.query.to)
    load()
  },
)

onMounted(async () => {
  await ensureServiceDeployCatalog()
  if (route.query.to) selectedId.value = String(route.query.to)
  await load()
})
</script>

<style scoped>
.rb-alert {
  margin-bottom: 16px;
}
.rb-plan {
  margin: 0;
  padding-left: 18px;
}
.rb-compare {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.rb-compare-card {
  min-width: 0;
}
.submit-block-hint {
  margin: 0 0 12px;
  color: var(--color-text-3);
}
.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
.is-nums {
  font-variant-numeric: tabular-nums;
}
.is-muted {
  color: var(--color-text-3);
}
.primary-link {
  color: rgb(var(--primary-6));
}
.rb-row-selected {
  background: var(--color-fill-2);
}
.disabled-btn-wrap {
  display: inline-flex;
}
@media (max-width: 960px) {
  .rb-compare {
    grid-template-columns: 1fr;
  }
}
</style>
