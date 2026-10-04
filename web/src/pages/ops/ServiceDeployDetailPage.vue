<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="deploy">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">部署 {{ shortDeployId(deploy.id) }}</h1>
              <a-tag size="medium" :color="deployStatusColor(deploy.status)">
                {{ deployStatusLabel(deploy.status) }}
              </a-tag>
              <a-tag size="medium" color="arcoblue">{{ deployStrategyLabel(deploy.strategy) }}</a-tag>
              <a-tag v-if="deployExecutionLabel(deploy)" size="medium" color="cyan">
                {{ deployExecutionLabel(deploy) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc detail-hero-meta">
              <span>{{ deployArtifactText(deploy) }}</span>
              <span v-if="unit?.name" class="meta-sep">·</span>
              <router-link
                v-if="unit?.id"
                class="primary-link"
                :to="{ name: 'DeployUnitDetail', params: { id: unit.id } }"
              >
                {{ unit.name }}
              </router-link>
              <span v-if="deploy.create_at" class="meta-sep">·</span>
              <span v-if="deploy.create_at">{{ formatDeployTime(deploy.create_at) }}</span>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button size="small" :loading="acting" @click="refreshAll">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <a-button
              v-if="canRetryDeploy(deploy)"
              size="small"
              type="primary"
              :loading="acting"
              @click="retryDeploy"
            >
              重试部署
            </a-button>
            <a-button
              v-if="canSyncDeploy(deploy)"
              size="small"
              type="outline"
              :loading="acting"
              @click="syncDeploy"
            >
              同步状态
            </a-button>
            <a-button
              v-if="canAdvanceDeploy(deploy)"
              size="small"
              type="primary"
              :loading="acting"
              @click="advanceDeploy"
            >
              推进
            </a-button>
            <a-button
              v-if="!isTerminalDeployStatus(deploy.status)"
              size="small"
              status="warning"
              :loading="acting"
              @click="cancelDeploy"
            >
              取消
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <section v-if="diagnosis" class="detail-block page-panel deploy-diagnosis">
            <a-alert :type="diagnosis.type" :show-icon="true">
              <template #title>{{ diagnosis.title }}</template>
              <p class="diagnosis-desc">{{ diagnosis.description }}</p>
              <ul v-if="diagnosis.hints?.length" class="diagnosis-hints">
                <li v-for="(hint, idx) in diagnosis.hints" :key="idx">{{ hint }}</li>
              </ul>
              <div v-if="diagnosisActions.length" class="diagnosis-actions">
                <a-button
                  v-for="act in diagnosisActions"
                  :key="act.key"
                  size="small"
                  :type="act.primary ? 'primary' : 'outline'"
                  @click="act.onClick"
                >
                  {{ act.label }}
                </a-button>
              </div>
            </a-alert>
          </section>

          <div class="detail-blocks">
            <section class="detail-block">
              <h3 class="detail-block-title">状态与说明</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">当前状态</div>
                  <div class="detail-field-value">
                    <a-tag size="small" :color="deployStatusColor(deploy.status)">
                      {{ deployStatusLabel(deploy.status) }}
                    </a-tag>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">执行方式</div>
                  <div class="detail-field-value">{{ deployExecutionLabel(deploy) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">来源</div>
                  <div class="detail-field-value">{{ deploySourceLabel(deploy.deploy_source) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">创建人</div>
                  <div class="detail-field-value">{{ deploy.create_by || '-' }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">开始时间</div>
                  <div class="detail-field-value">{{ formatDeployTime(deploy.started_at) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">结束时间</div>
                  <div class="detail-field-value">{{ formatDeployTime(deploy.finished_at) }}</div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">说明 / 错误</div>
                  <div class="detail-field-value deploy-message-full">
                    {{ deployAttentionMessage(deploy) || deploy.message || '—' }}
                  </div>
                </div>
              </div>
            </section>

            <section class="detail-block">
              <h3 class="detail-block-title">关联对象</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">部署单元</div>
                  <div class="detail-field-value">
                    <router-link
                      v-if="deploy.deploy_unit_id"
                      class="primary-link"
                      :to="{ name: 'DeployUnitDetail', params: { id: deploy.deploy_unit_id }, query: { tab: 'deploys' } }"
                    >
                      {{ unit?.name || shortDeployId(deploy.deploy_unit_id) }}
                    </router-link>
                    <span v-else class="is-muted">-</span>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">发布会话</div>
                  <div class="detail-field-value">
                    <router-link
                      v-if="deploy.release_session_id"
                      class="primary-link"
                      :to="{ name: 'ReleaseSessionDetail', params: { id: deploy.release_session_id }, query: { tab: 'deploys' } }"
                    >
                      {{ releaseSessionLabel }}
                    </router-link>
                    <span v-else class="is-muted">-</span>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">流水线任务</div>
                  <div class="detail-field-value">
                    <a
                      v-if="deploy.pipeline_task_id"
                      class="primary-link"
                      href="javascript:;"
                      @click.prevent="goPipelineTask"
                    >
                      {{ shortDeployId(deploy.pipeline_task_id) }}
                    </a>
                    <span v-else class="is-muted">-</span>
                  </div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">Pipeline 模板</div>
                  <div class="detail-field-value is-muted">
                    {{ deploy.pipeline_id ? shortDeployId(deploy.pipeline_id) : '-' }}
                  </div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">记录 ID</div>
                  <div class="detail-field-value is-muted"><code>{{ deploy.id }}</code></div>
                </div>
              </div>
            </section>

            <section class="detail-block">
              <h3 class="detail-block-title">制品与策略</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">制品</div>
                  <div class="detail-field-value">{{ deployArtifactText(deploy) }}</div>
                </div>
                <div class="detail-field">
                  <div class="detail-field-label">策略</div>
                  <div class="detail-field-value">{{ deployStrategyLabel(deploy.strategy) }}</div>
                </div>
                <div v-if="deploy.config_release_no" class="detail-field">
                  <div class="detail-field-label">配置发布号</div>
                  <div class="detail-field-value">{{ deploy.config_release_no }}</div>
                </div>
                <div v-if="deploy.breakglass_reason" class="detail-field is-full">
                  <div class="detail-field-label">紧急上线原因</div>
                  <div class="detail-field-value">{{ deploy.breakglass_reason }}</div>
                </div>
                <div v-if="deploy.remark" class="detail-field is-full">
                  <div class="detail-field-label">备注</div>
                  <div class="detail-field-value">{{ deploy.remark }}</div>
                </div>
              </div>
            </section>

            <section v-if="showProgress" class="detail-block">
              <h3 class="detail-block-title">执行进度</h3>
              <div class="detail-fields">
                <div class="detail-field">
                  <div class="detail-field-label">波次</div>
                  <div class="detail-field-value">
                    {{ deploy.progress?.current_wave || 0 }} / {{ deploy.progress?.total_waves || 0 }}
                  </div>
                </div>
                <div v-if="deploy.strategy === 'canary'" class="detail-field">
                  <div class="detail-field-label">金丝雀权重</div>
                  <div class="detail-field-value">{{ deploy.progress?.canary_weight ?? 0 }}%</div>
                </div>
                <div v-if="deploy.strategy === 'blue_green'" class="detail-field">
                  <div class="detail-field-label">颜色</div>
                  <div class="detail-field-value">
                    {{ deploy.progress?.current_color || '-' }} → {{ deploy.progress?.target_color || '-' }}
                  </div>
                </div>
                <div class="detail-field is-full">
                  <div class="detail-field-label">待处理实例</div>
                  <div class="detail-field-value is-muted">
                    {{ (deploy.progress?.pending_keys || []).length ? deploy.progress.pending_keys.join(', ') : '无' }}
                  </div>
                </div>
              </div>
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="部署记录不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import { Message, Modal } from '@arco-design/web-vue'
import API from '@/api'
import { useFootprintBack, hasFootprint } from '@/composables/useFootprintBack'
import { releaseSessionProgressLabel } from '@/utils/releaseSession'
import {
  canAdvanceDeploy,
  canRetryDeploy,
  canSyncDeploy,
  deployAttentionMessage,
  deployArtifactText,
  deployExecutionLabel,
  deploySourceLabel,
  deployStatusColor,
  deployStatusLabel,
  deployStrategyLabel,
  diagnoseDeployIssue,
  formatDeployTime,
  isTerminalDeployStatus,
  shortDeployId,
  syncDeployToast,
} from '@/utils/serviceDeploy'

const route = useRoute()
const router = useRouter()
const deployId = computed(() => String(route.params.id || ''))

const loading = ref(false)
const acting = ref(false)
const deploy = ref(null)
const unit = ref(null)
const releaseSession = ref(null)

const fallbackRoute = computed(() => {
  const from = String(route.query.from || '')
  if (from === 'release_session' && route.query.release_session_id) {
    return {
      name: 'ReleaseSessionDetail',
      params: { id: route.query.release_session_id },
      query: { tab: 'deploys' },
    }
  }
  if (from === 'deploy_unit' && route.query.deploy_unit_id) {
    return {
      name: 'DeployUnitDetail',
      params: { id: route.query.deploy_unit_id },
      query: { tab: 'deploys' },
    }
  }
  if (deploy.value?.release_session_id) {
    return {
      name: 'ReleaseSessionDetail',
      params: { id: deploy.value.release_session_id },
      query: { tab: 'deploys' },
    }
  }
  if (deploy.value?.deploy_unit_id) {
    return {
      name: 'DeployUnitDetail',
      params: { id: deploy.value.deploy_unit_id },
      query: { tab: 'deploys' },
    }
  }
  return { name: 'DeployManage' }
})

const { goBack: footprintBack } = useFootprintBack({ name: 'DeployManage' })

const goBack = () => {
  if (hasFootprint()) {
    footprintBack()
    return
  }
  router.push(fallbackRoute.value)
}

const diagnosis = computed(() => diagnoseDeployIssue(deploy.value))

const releaseSessionLabel = computed(() => {
  if (!deploy.value?.release_session_id) return '-'
  if (releaseSession.value) return releaseSessionProgressLabel(releaseSession.value)
  return shortDeployId(deploy.value.release_session_id)
})

const showProgress = computed(() => {
  const p = deploy.value?.progress
  if (!p) return false
  return (p.total_waves || 0) > 0 || (p.pending_keys || []).length > 0
})

const diagnosisActions = computed(() => {
  const acts = []
  const d = deploy.value
  if (!d) return acts
  if (canRetryDeploy(d)) {
    acts.push({ key: 'retry', label: '重试部署', primary: true, onClick: retryDeploy })
  } else if (canSyncDeploy(d)) {
    acts.push({ key: 'sync', label: '同步状态', primary: true, onClick: syncDeploy })
  }
  if (d.deploy_unit_id) {
    acts.push({
      key: 'unit',
      label: '打开部署单元',
      primary: !canSyncDeploy(d),
      onClick: () =>
        router.push({
          name: 'DeployUnitDetail',
          params: { id: d.deploy_unit_id },
          query: { tab: 'deploys' },
        }),
    })
  }
  if (d.release_session_id) {
    acts.push({
      key: 'session',
      label: '返回发布会话',
      onClick: () =>
        router.push({
          name: 'ReleaseSessionDetail',
          params: { id: d.release_session_id },
          query: { tab: 'deploys' },
        }),
    })
  }
  return acts
})

const loadDeploy = async () => {
  if (!deployId.value) return
  deploy.value = await API.mdeploy.ServiceDeployDetail(deployId.value)
}

const loadRelated = async () => {
  const d = deploy.value
  if (!d) return
  const tasks = []
  if (d.deploy_unit_id) {
    tasks.push(
      API.mdeploy.DeployUnitDetail(d.deploy_unit_id)
        .then((u) => {
          unit.value = u
        })
        .catch(() => {
          unit.value = null
        }),
    )
  } else {
    unit.value = null
  }
  if (d.release_session_id) {
    tasks.push(
      API.mdeploy.ReleaseSessionDetail(d.release_session_id)
        .then((s) => {
          releaseSession.value = s
        })
        .catch(() => {
          releaseSession.value = null
        }),
    )
  } else {
    releaseSession.value = null
  }
  await Promise.all(tasks)
}

const refreshAll = async () => {
  loading.value = true
  try {
    await loadDeploy()
    await loadRelated()
  } catch (e) {
    deploy.value = null
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const syncDeploy = async () => {
  if (!deploy.value?.id) return
  acting.value = true
  try {
    deploy.value = await API.mdeploy.SyncServiceDeploy(deploy.value.id)
    const toast = syncDeployToast(deploy.value)
    if (toast.type === 'warning') Message.warning(toast.text)
    else Message.success(toast.text)
    await loadRelated()
  } catch (e) {
    Message.error(e?.message || '同步失败')
  } finally {
    acting.value = false
  }
}

const retryDeploy = async () => {
  if (!deploy.value?.id) return
  acting.value = true
  try {
    deploy.value = await API.mdeploy.RetryServiceDeploy(deploy.value.id, {})
    if (deploy.value?.status === 'failed') {
      Message.warning(deploy.value.message || '重试后仍失败')
    } else {
      Message.success('已重新发起部署')
    }
    await loadRelated()
  } catch (e) {
    Message.error(e?.message || '重试失败')
  } finally {
    acting.value = false
  }
}

const advanceDeploy = async () => {
  if (!deploy.value?.id) return
  acting.value = true
  try {
    deploy.value = await API.mdeploy.AdvanceServiceDeploy(deploy.value.id, { action: 'continue_batch' })
    Message.success('已推进')
  } catch (e) {
    Message.error(e?.message || '推进失败')
  } finally {
    acting.value = false
  }
}

const cancelDeploy = () => {
  if (!deploy.value?.id) return
  Modal.confirm({
    title: '取消部署',
    content: '确认取消本条部署记录？进行中的执行可能被中断。',
    okButtonProps: { status: 'warning' },
    onOk: async () => {
      acting.value = true
      try {
        deploy.value = await API.mdeploy.CancelServiceDeploy(deploy.value.id, {})
        Message.success('已取消')
      } catch (e) {
        Message.error(e?.message || '取消失败')
      } finally {
        acting.value = false
      }
    },
  })
}

const goPipelineTask = () => {
  const taskId = deploy.value?.pipeline_task_id
  if (!taskId) return
  router.push({ name: 'PipelineTaskDetail', params: { id: taskId } })
}

onMounted(refreshAll)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.deploy-diagnosis {
  padding: 16px 20px;
}

.diagnosis-desc {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.diagnosis-hints {
  margin: 10px 0 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.diagnosis-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.deploy-message-full {
  word-break: break-word;
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
}

.meta-sep {
  margin: 0 6px;
  color: var(--color-text-4);
}
</style>
